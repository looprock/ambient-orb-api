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

// thresholdsMap contains all keyword thresholds based on monthly averages
var thresholdsMap = map[string]KeywordThreshold{
	// Positive sentiments
	"kindness":     {LowThreshold: 32, HighThreshold: 96},    // avg: 64
	"happiness":    {LowThreshold: 40, HighThreshold: 120},   // avg: 80
	"love":         {LowThreshold: 747, HighThreshold: 2241}, // avg: 1494
	"peace":        {LowThreshold: 285, HighThreshold: 856},  // avg: 571
	"breakthrough": {LowThreshold: 71, HighThreshold: 213},   // avg: 142
	"recovery":     {LowThreshold: 225, HighThreshold: 676},  // avg: 451
	"victory":      {LowThreshold: 355, HighThreshold: 1066}, // avg: 711
	"growth":       {LowThreshold: 609, HighThreshold: 1828}, // avg: 1219
	"innovation":   {LowThreshold: 242, HighThreshold: 726},  // avg: 484
	"agreement":    {LowThreshold: 261, HighThreshold: 783},  // avg: 522

	// Negative sentiments
	"war":      {LowThreshold: 1079, HighThreshold: 3238}, // avg: 2159
	"violence": {LowThreshold: 195, HighThreshold: 586},   // avg: 391
	"sadness":  {LowThreshold: 26, HighThreshold: 78},     // avg: 52
	"anger":    {LowThreshold: 64, HighThreshold: 208},    // avg: 139
	"crisis":   {LowThreshold: 357, HighThreshold: 1072},  // avg: 715
	"collapse": {LowThreshold: 102, HighThreshold: 307},   // avg: 205
	"conflict": {LowThreshold: 187, HighThreshold: 561},   // avg: 374
	"scandal":  {LowThreshold: 61, HighThreshold: 183},    // avg: 122
	"decline":  {LowThreshold: 179, HighThreshold: 537},   // avg: 358
	"threat":   {LowThreshold: 291, HighThreshold: 873},   // avg: 582
}

// CalculateLevel determines the sentiment level based on count and keyword
func CalculateLevel(keyword string, count int) (models.SentimentLevel, error) {
	threshold, exists := thresholdsMap[keyword]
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
	_, exists := thresholdsMap[keyword]
	return exists
}

// GetAllKeywords returns a list of all supported keywords
func GetAllKeywords() []string {
	keywords := make([]string, 0, len(thresholdsMap))
	for k := range thresholdsMap {
		keywords = append(keywords, k)
	}
	return keywords
}
