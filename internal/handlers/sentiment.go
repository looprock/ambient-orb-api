package handlers

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"time"

	"github.com/yourusername/ambient-orb-api/internal/models"
	"github.com/yourusername/ambient-orb-api/internal/newsapi"
	"github.com/yourusername/ambient-orb-api/internal/redis"
	"github.com/yourusername/ambient-orb-api/internal/thresholds"
)

// SentimentHandler handles sentiment API requests
type SentimentHandler struct {
	newsClient *newsapi.Client
	cache      *redis.Cache
}

// NewSentimentHandler creates a new sentiment handler
func NewSentimentHandler(newsClient *newsapi.Client, cache *redis.Cache) *SentimentHandler {
	return &SentimentHandler{
		newsClient: newsClient,
		cache:      cache,
	}
}

// getYesterday returns yesterday's date
func getYesterday() time.Time {
	now := time.Now()
	return time.Date(now.Year(), now.Month(), now.Day()-1, 0, 0, 0, 0, time.UTC)
}

// HandleGetSentiment handles GET /api/sentiment/:keyword
func (h *SentimentHandler) HandleGetSentiment(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Extract keyword from path (format: /api/sentiment/{keyword})
	keyword := r.PathValue("keyword")
	if keyword == "" {
		h.writeError(w, http.StatusBadRequest, "keyword is required")
		return
	}

	// Validate keyword
	if !thresholds.IsValidKeyword(keyword) {
		h.writeError(w, http.StatusBadRequest, fmt.Sprintf("invalid keyword: %s", keyword))
		return
	}

	ctx := r.Context()
	yesterday := getYesterday()

	// Get average for the keyword
	average, err := thresholds.GetAverage(keyword)
	if err != nil {
		log.Printf("failed to get average: %v", err)
		h.writeError(w, http.StatusInternalServerError, "failed to get keyword average")
		return
	}

	// Try to get from cache first (if cache is available)
	if h.cache != nil {
		cached, err := h.cache.Get(ctx, keyword, yesterday)
		if err != nil {
			log.Printf("cache error: %v", err)
			// Continue to fetch from API on cache error
		}

		if cached != nil {
			// Cache hit
			response := models.SentimentResponse{
				Level:   cached.Level,
				Count:   cached.Count,
				Cached:  true,
				Keyword: keyword,
				Average: average,
			}
			h.writeJSON(w, http.StatusOK, response)
			return
		}
	}

	// Cache miss - fetch from NewsAPI
	count, err := h.fetchAndCache(ctx, keyword, yesterday)
	if err != nil {
		log.Printf("failed to fetch sentiment: %v", err)
		h.writeError(w, http.StatusInternalServerError, "failed to fetch news data")
		return
	}

	// Calculate level
	level, err := thresholds.CalculateLevel(keyword, count)
	if err != nil {
		log.Printf("failed to calculate level: %v", err)
		h.writeError(w, http.StatusInternalServerError, "failed to calculate sentiment level")
		return
	}

	response := models.SentimentResponse{
		Level:   level,
		Count:   count,
		Cached:  false,
		Keyword: keyword,
		Average: average,
	}

	h.writeJSON(w, http.StatusOK, response)
}

// fetchAndCache fetches news count and caches the result
func (h *SentimentHandler) fetchAndCache(ctx context.Context, keyword string, date time.Time) (int, error) {
	// Fetch from NewsAPI
	count, err := h.newsClient.GetArticleCount(ctx, keyword, date)
	if err != nil {
		return 0, err
	}

	// Calculate level
	level, err := thresholds.CalculateLevel(keyword, count)
	if err != nil {
		return 0, err
	}

	// Cache the result (if cache is available)
	if h.cache != nil {
		entry := &models.CacheEntry{
			Level: level,
			Count: count,
		}

		if err := h.cache.Set(ctx, keyword, date, entry); err != nil {
			log.Printf("failed to cache result: %v", err)
			// Don't return error - the fetch was successful
		}
	}

	return count, nil
}

// HandleListKeywords handles GET /api/keywords
func (h *SentimentHandler) HandleListKeywords(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	keywords := thresholds.GetAllKeywords()
	h.writeJSON(w, http.StatusOK, map[string]interface{}{
		"keywords": keywords,
	})
}

// HandleHealthCheck handles GET /health
func (h *SentimentHandler) HandleHealthCheck(w http.ResponseWriter, r *http.Request) {
	h.writeJSON(w, http.StatusOK, map[string]string{
		"status": "healthy",
	})
}

// writeJSON writes a JSON response
func (h *SentimentHandler) writeJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(data); err != nil {
		log.Printf("failed to encode response: %v", err)
	}
}

// writeError writes a JSON error response
func (h *SentimentHandler) writeError(w http.ResponseWriter, status int, message string) {
	h.writeJSON(w, status, map[string]string{
		"error": message,
	})
}
