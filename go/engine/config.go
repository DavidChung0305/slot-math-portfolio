// Package engine is the Go settlement engine, cross-validated against python/slotmath.
package engine

import (
	"encoding/json"
	"os"
)

// ScatterConfig mirrors the "scatter" block of game.json.
type ScatterConfig struct {
	Symbol string         `json:"symbol"`
	Pays   map[string]int `json:"pays"` // "3" -> 100 points
}

// Symbol mirrors one entry of the "symbols" array.
type Symbol struct {
	ID   string `json:"id"`
	Tier string `json:"tier"` // high, low, wild, scatter
}

// Config mirrors game.json. Fields not listed (e.g. free_game) are ignored.
type Config struct {
	Bet      int                       `json:"bet"`
	Symbols  []Symbol                  `json:"symbols"`
	Paytable map[string]map[string]int `json:"paytable"` // "H1" -> {"3": 70, ...}
	Scatter  ScatterConfig             `json:"scatter"`
	Reels    [][]string                `json:"reels"`
}

// PaySymbols returns the line-paying symbols (tier high/low) in game.json order.
// Go map iteration order is random, so column order comes from this slice.
func (c *Config) PaySymbols() []string {
	var ids []string
	for _, s := range c.Symbols {
		if s.Tier == "high" || s.Tier == "low" {
			ids = append(ids, s.ID)
		}
	}
	return ids
}

// LoadConfig reads game.json. Returns an error instead of panicking.
func LoadConfig(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}
