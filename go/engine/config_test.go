package engine

import "testing"

const configPath = "../../config/game.json"

func TestLoadConfig(t *testing.T) {
	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Bet != 50 {
		t.Errorf("Bet = %d, want 50", cfg.Bet)
	}
	if len(cfg.Reels) != 5 {
		t.Fatalf("len(Reels) = %d, want 5", len(cfg.Reels))
	}
	for i, reel := range cfg.Reels {
		if len(reel) != 30 {
			t.Errorf("reel %d length = %d, want 30", i+1, len(reel))
		}
	}
	if got := cfg.Paytable["H1"]["5"]; got != 700 {
		t.Errorf("H1 five-of-a-kind = %d, want 700", got)
	}
	if got := cfg.Scatter.Pays["5"]; got != 2500 {
		t.Errorf("scatter 5 pays = %d, want 2500", got)
	}
}

func TestLoadConfigMissingFile(t *testing.T) {
	if _, err := LoadConfig("no_such_file.json"); err == nil {
		t.Error("expected an error for a missing file, got nil")
	}
}
