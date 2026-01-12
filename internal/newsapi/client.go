package newsapi

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"time"

	"github.com/yourusername/ambient-orb-api/internal/models"
)

const (
	baseURL        = "https://newsapi.org/v2/everything"
	requestTimeout = 10 * time.Second
)

// Client handles interactions with the NewsAPI service
type Client struct {
	apiKey     string
	httpClient *http.Client
}

// NewClient creates a new NewsAPI client
func NewClient(apiKey string) *Client {
	return &Client{
		apiKey: apiKey,
		httpClient: &http.Client{
			Timeout: requestTimeout,
		},
	}
}

// GetArticleCount fetches the total number of articles for a keyword on a specific date
func (c *Client) GetArticleCount(ctx context.Context, keyword string, date time.Time) (int, error) {
	// Format date as YYYY-MM-DD
	dateStr := date.Format("2006-01-02")

	// Build query parameters
	params := url.Values{}
	params.Add("q", keyword)
	params.Add("apiKey", c.apiKey)
	params.Add("from", dateStr)
	params.Add("to", dateStr)
	params.Add("pageSize", "1") // We only need the count, not the articles

	requestURL := fmt.Sprintf("%s?%s", baseURL, params.Encode())

	// Create request with context
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, requestURL, nil)
	if err != nil {
		return 0, fmt.Errorf("failed to create request: %w", err)
	}

	// Execute request
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return 0, fmt.Errorf("failed to execute request: %w", err)
	}
	defer resp.Body.Close()

	// Check status code
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return 0, fmt.Errorf("newsapi returned status %d: %s", resp.StatusCode, string(body))
	}

	// Parse response
	var apiResp models.NewsAPIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return 0, fmt.Errorf("failed to decode response: %w", err)
	}

	// Check response status
	if apiResp.Status != "ok" {
		return 0, fmt.Errorf("newsapi returned status: %s", apiResp.Status)
	}

	return apiResp.TotalResults, nil
}
