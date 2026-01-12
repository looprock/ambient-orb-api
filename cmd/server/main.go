package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/yourusername/ambient-orb-api/internal/handlers"
	"github.com/yourusername/ambient-orb-api/internal/newsapi"
	"github.com/yourusername/ambient-orb-api/internal/redis"
	"github.com/yourusername/ambient-orb-api/pkg/middleware"
)

func main() {
	// Load configuration from environment
	newsAPIKey := os.Getenv("NEWS_API_KEY")
	if newsAPIKey == "" {
		log.Fatal("NEWS_API_KEY environment variable is required")
	}

	apiKey := os.Getenv("API_KEY")
	if apiKey == "" {
		log.Fatal("API_KEY environment variable is required")
	}

	redisAddr := getEnv("REDIS_ADDR", "localhost:6379")
	redisPassword := getEnv("REDIS_PASSWORD", "")
	port := getEnv("PORT", "8080")

	// Initialize NewsAPI client
	newsClient := newsapi.NewClient(newsAPIKey)

	// Initialize Redis cache (optional - continue without it if unavailable)
	cache, err := redis.NewCache(redisAddr, redisPassword, 0)
	if err != nil {
		log.Printf("WARNING: Redis unavailable, continuing without cache: %v", err)
		cache = nil
	} else {
		log.Println("Redis cache connected")
	}
	defer func() {
		if cache != nil {
			cache.Close()
		}
	}()

	// Initialize handlers
	sentimentHandler := handlers.NewSentimentHandler(newsClient, cache)

	// Setup router using Go 1.22 enhanced ServeMux
	mux := http.NewServeMux()

	// API routes
	mux.HandleFunc("GET /api/sentiment/{keyword}", sentimentHandler.HandleGetSentiment)
	mux.HandleFunc("GET /api/keywords", sentimentHandler.HandleListKeywords)
	mux.HandleFunc("GET /health", sentimentHandler.HandleHealthCheck)

	// Apply middleware chain
	handler := middleware.Recovery(
		middleware.Logging(
			middleware.CORS(
				middleware.APIKeyAuth(apiKey)(mux),
			),
		),
	)

	// Create server
	server := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in goroutine
	go func() {
		log.Printf("Starting server on port %s", port)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server error: %v", err)
		}
	}()

	// Wait for interrupt signal for graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Println("Shutting down server...")

	// Graceful shutdown with timeout
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("server forced to shutdown: %v", err)
	}

	log.Println("Server stopped")
}

// getEnv gets an environment variable with a default value
func getEnv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}
