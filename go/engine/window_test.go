package engine

import (
	"reflect"
	"testing"
)

func loadTestConfig(t *testing.T) *Config {
	t.Helper()
	cfg, err := LoadConfig(configPath)
	if err != nil {
		t.Fatal(err)
	}
	return cfg
}

func TestPaySymbolsOrder(t *testing.T) {
	cfg := loadTestConfig(t)
	want := []string{"H1", "H2", "H3", "A", "K", "Q", "J", "T"}
	if got := cfg.PaySymbols(); !reflect.DeepEqual(got, want) {
		t.Errorf("PaySymbols = %v, want %v", got, want)
	}
}

// Same cases as python/tests/test_exact.py.
func TestWindowCounts(t *testing.T) {
	cfg := loadTestConfig(t)
	syms := cfg.PaySymbols()
	reel2 := cfg.Reels[1]

	cases := []struct {
		name string
		stop int
		want []int
	}{
		// stop 29 wraps: cells 29, 0, 1 = H3 J T
		{"wrap around", 29, []int{0, 0, 1, 0, 0, 0, 1, 1}},
		// stop 4: A W S -> W adds 1 to every symbol
		{"wild adds to all", 4, []int{1, 1, 1, 2, 1, 1, 1, 1}},
	}
	counts := WindowCounts(reel2, syms, 3, "W")
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := counts[tc.stop]; !reflect.DeepEqual(got, tc.want) {
				t.Errorf("reel 2 stop %d = %v, want %v", tc.stop, got, tc.want)
			}
		})
	}
}

// Each symbol is seen by exactly rows windows (double counting: column sum = 3c),
// so without wild the column sum must equal 3 * (count of that symbol on the reel).
func TestWindowCountsColumnSum(t *testing.T) {
	cfg := loadTestConfig(t)
	syms := cfg.PaySymbols()
	for i, reel := range cfg.Reels {
		counts := WindowCounts(reel, syms, 3, "")
		for j, sym := range syms {
			c, sum := 0, 0
			for _, cell := range reel {
				if cell == sym {
					c++
				}
			}
			for p := range counts {
				sum += counts[p][j]
			}
			if sum != 3*c {
				t.Errorf("reel %d %s: column sum %d, want 3c = %d", i+1, sym, sum, 3*c)
			}
		}
	}
}
