package parser

import (
	"encoding/json"
	"fmt"
	"os"
)

// ItemCount represents an item with its amount
type ItemCount struct {
	Item   string  `json:"item"`
	Amount float64 `json:"amount"`
}

// FactorioStats represents the complete structure of the Factorio stats JSON
type FactorioStats struct {
	GameID          float64     `json:"game_id"`
	InGameTime      int         `json:"in_game_time"`
	RocketsLaunched int         `json:"rockets_launched"`
	Kill            []ItemCount `json:"kill"`
	Items           []ItemCount `json:"items"`
	ItemsOutput     []ItemCount `json:"items_output"`
	Fluids          []ItemCount `json:"fluids"`
	Build           []ItemCount `json:"build"`
	Electric        []ItemCount `json:"electric"`
}

// ParseStatsFile reads and parses the Factorio stats JSON file
func ParseStatsFile(filePath string) (*FactorioStats, error) {
	data, err := os.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read stats file: %w", err)
	}

	var stats FactorioStats
	if err := json.Unmarshal(data, &stats); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	return &stats, nil
}

// ValidateStats performs basic validation on the parsed stats
func ValidateStats(stats *FactorioStats) error {
	if stats.GameID == 0 {
		return fmt.Errorf("invalid game_id: zero value")
	}

	if stats.InGameTime < 0 {
		return fmt.Errorf("invalid in_game_time: %d", stats.InGameTime)
	}

	return nil
}
