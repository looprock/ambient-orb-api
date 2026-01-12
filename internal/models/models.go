package models

import "time"

// SentimentLevel represents the categorization of news article counts
type SentimentLevel string

const (
	LevelLow  SentimentLevel = "low"
	LevelMid  SentimentLevel = "mid"
	LevelHigh SentimentLevel = "high"
)

// SentimentResponse is the API response structure
type SentimentResponse struct {
	Level   SentimentLevel `json:"level"`
	Count   int            `json:"count"`
	Cached  bool           `json:"cached"`
	Keyword string         `json:"keyword"`
	Average int            `json:"average"`
}

// NewsAPIResponse represents the response from NewsAPI
type NewsAPIResponse struct {
	Status       string        `json:"status"`
	TotalResults int           `json:"totalResults"`
	Articles     []NewsArticle `json:"articles"`
}

// NewsArticle represents a single news article (simplified)
type NewsArticle struct {
	Title       string    `json:"title"`
	Description string    `json:"description"`
	PublishedAt time.Time `json:"publishedAt"`
}

// CacheEntry represents a cached sentiment result
type CacheEntry struct {
	Level SentimentLevel `json:"level"`
	Count int            `json:"count"`
}
