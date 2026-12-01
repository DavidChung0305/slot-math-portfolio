package engine

import "testing"

// Same cases as python/tests/test_exact.py.

var testPays = map[string]int{"3": 10, "4": 30, "5": 100}

func TestSymbolWin(t *testing.T) {
	cases := []struct {
		name string
		c    [5]int
		want int
	}{
		{"three of a kind", [5]int{1, 2, 1, 0, 3}, 20}, // 2 ways x 10
		{"four of a kind", [5]int{2, 1, 1, 3, 0}, 180}, // 6 ways x 30
		{"five of a kind", [5]int{1, 1, 2, 1, 2}, 400}, // 4 ways x 100
		{"reel 1 missing", [5]int{0, 1, 2, 3, 2}, 0},
		{"gap on reel 3", [5]int{1, 2, 0, 3, 2}, 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := SymbolWin(tc.c, testPays); got != tc.want {
				t.Errorf("SymbolWin(%v) = %d, want %d", tc.c, got, tc.want)
			}
		})
	}
}

func TestBoardWin(t *testing.T) {
	e := NewEngine(loadTestConfig(t))
	cases := []struct {
		name  string
		stops [5]int
		want  int
	}{
		{"scatter exactly three", [5]int{0, 0, 4, 3, 2}, 100},
		{"scatter exactly two", [5]int{0, 0, 4, 0, 2}, 0},
		{"five scatters", [5]int{0, 4, 7, 4, 3}, 2500},
		// K on reel 1 + W on reels 2-5: H1 700 + H2 400 + K 16 ways x 140
		{"max line win", [5]int{18, 3, 1, 4, 6}, 700 + 400 + 16*140},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := e.BoardWin(tc.stops); got != tc.want {
				t.Errorf("BoardWin(%v) = %d, want %d", tc.stops, got, tc.want)
			}
		})
	}
}

// Exhaustive 30^5 boards: same regression numbers as pytest
// (total points cross-checked with Excel Scatter!F7).
func TestAllBoards(t *testing.T) {
	if testing.Short() {
		t.Skip("exhaustive 30^5 boards skipped in -short mode")
	}
	e := NewEngine(loadTestConfig(t))
	var total int64
	maxWin, nMax, n2500, nBoards := 0, 0, 0, 0
	e.ForEachBoard(func(_ [5]int, w int) {
		nBoards++
		total += int64(w)
		switch {
		case w > maxWin:
			maxWin, nMax = w, 1
		case w == maxWin:
			nMax++
		}
		if w == 2500 {
			n2500++
		}
	})
	if nBoards != 24_300_000 {
		t.Errorf("boards = %d, want 30^5 = 24,300,000", nBoards)
	}
	if total != 841_463_640 {
		t.Errorf("total points = %d, want 841,463,640", total)
	}
	if maxWin != 3340 || nMax != 12 {
		t.Errorf("max win = %d on %d boards, want 3340 on 12", maxWin, nMax)
	}
	if n2500 != 243 {
		t.Errorf("boards winning 2500 = %d, want 3^5 = 243", n2500)
	}
}
