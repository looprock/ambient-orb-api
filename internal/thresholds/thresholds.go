package thresholds

import (
	"fmt"
	"github.com/yourusername/ambient-orb-api/internal/models"
)

// KeywordThreshold defines the thresholds for a keyword
type KeywordThreshold struct {
	LowThreshold  int
	HighThreshold int
}

// keywordAverages contains the monthly averages for each keyword
var keywordAverages = map[string]int{
	// Positive sentiments
	"kindness":     64,
	"happiness":    80,
	"love":         1494,
	"peace":        571,
	"breakthrough": 142,
	"recovery":     451,
	"victory":      711,
	"growth":       1219,
	"innovation":   484,
	"agreement":    522,

	// Negative sentiments
	"war":      2159,
	"violence": 391,
	"sadness":  52,
	"anger":    139,
	"crisis":   715,
	"collapse": 205,
	"conflict": 374,
	"scandal":  122,
	"decline":  358,
	"threat":   582,
}

// calculateThresholds computes low and high thresholds from an average
// Low threshold: 20% below average
// High threshold: 20% above average
func calculateThresholds(average int) KeywordThreshold {
	low := int(float64(average) * 0.8)
	high := int(float64(average) * 1.1)
	return KeywordThreshold{
		LowThreshold:  low,
		HighThreshold: high,
	}
}

// getThreshold retrieves or calculates the threshold for a keyword
func getThreshold(keyword string) (KeywordThreshold, bool) {
	average, exists := keywordAverages[keyword]
	if !exists {
		return KeywordThreshold{}, false
	}
	return calculateThresholds(average), true
}

// CalculateLevel determines the sentiment level based on count and keyword
func CalculateLevel(keyword string, count int) (models.SentimentLevel, error) {
	threshold, exists := getThreshold(keyword)
	if !exists {
		return "", fmt.Errorf("unknown keyword: %s", keyword)
	}

	if count < threshold.LowThreshold {
		return models.LevelLow, nil
	} else if count <= threshold.HighThreshold {
		return models.LevelMid, nil
	}
	return models.LevelHigh, nil
}

// IsValidKeyword checks if a keyword is supported
func IsValidKeyword(keyword string) bool {
	_, exists := keywordAverages[keyword]
	return exists
}

// GetAllKeywords returns a list of all supported keywords
func GetAllKeywords() []string {
	keywords := make([]string, 0, len(keywordAverages))
	for k := range keywordAverages {
		keywords = append(keywords, k)
	}
	return keywords
}

// GetAverage returns the average value for a keyword
func GetAverage(keyword string) (int, error) {
	average, exists := keywordAverages[keyword]
	if !exists {
		return 0, fmt.Errorf("unknown keyword: %s", keyword)
	}
	return average, nil
}
