package engine

import "strconv"

// SymbolWin is the ways win (in points) of one symbol on one board.
// c holds the symbol's window counts on reels 1-5 (wilds already added);
// pays maps "3"/"4"/"5" to points per way. Only the longest run from reel 1 pays.
func SymbolWin(c [5]int, pays map[string]int) int {
	ways3 := c[0] * c[1] * c[2]
	if c[3] == 0 {
		return ways3 * pays["3"]
	}
	if c[4] == 0 {
		return ways3 * c[3] * pays["4"]
	}
	return ways3 * c[3] * c[4] * pays["5"]
}

// Engine holds the window-count tables so each board is settled by table lookups.
type Engine struct {
	cfg        *Config
	symbols    []string         // line symbols in game.json order
	pays       []map[string]int // pays[j] = paytable of symbols[j]
	counts     [5][][]int       // counts[i][p][j]: symbol j (plus W) on reel i at stop p
	scatters   [5][]int         // scatters[i][p]: number of S on reel i at stop p
	scatterPay [6]int           // scatterPay[k]: points for k scatters (0 if none)
}

// NewEngine builds the lookup tables. Reel 1 has no wild, so W is not added there
// (same as python/slotmath/exact.py).
func NewEngine(cfg *Config) *Engine {
	e := &Engine{cfg: cfg, symbols: cfg.PaySymbols()}
	for _, sym := range e.symbols {
		e.pays = append(e.pays, cfg.Paytable[sym])
	}
	for i, reel := range cfg.Reels {
		wild := "W"
		if i == 0 {
			wild = ""
		}
		e.counts[i] = WindowCounts(reel, e.symbols, 3, wild)
		s := WindowCounts(reel, []string{cfg.Scatter.Symbol}, 3, "")
		e.scatters[i] = make([]int, len(reel))
		for p := range s {
			e.scatters[i][p] = s[p][0]
		}
	}
	for k, pay := range cfg.Scatter.Pays {
		n, err := strconv.Atoi(k)
		if err == nil && n >= 0 && n < len(e.scatterPay) {
			e.scatterPay[n] = pay
		}
	}
	return e
}

// BoardWin is the total base-game win (points) of the board at the given stops:
// every symbol's ways win plus the scatter pay. Integer only.
func (e *Engine) BoardWin(stops [5]int) int {
	total := 0
	for j := range e.symbols {
		var c [5]int
		for i := 0; i < 5; i++ {
			c[i] = e.counts[i][stops[i]][j]
		}
		total += SymbolWin(c, e.pays[j])
	}
	n := 0
	for i := 0; i < 5; i++ {
		n += e.scatters[i][stops[i]]
	}
	return total + e.scatterPay[n]
}

// ForEachBoard calls fn for every one of the L1*L2*L3*L4*L5 boards, in the same
// order as NumPy's C-order flattening of all_board_wins (reel 1 slowest).
func (e *Engine) ForEachBoard(fn func(stops [5]int, win int)) {
	r := e.cfg.Reels
	var s [5]int
	for s[0] = 0; s[0] < len(r[0]); s[0]++ {
		for s[1] = 0; s[1] < len(r[1]); s[1]++ {
			for s[2] = 0; s[2] < len(r[2]); s[2]++ {
				for s[3] = 0; s[3] < len(r[3]); s[3]++ {
					for s[4] = 0; s[4] < len(r[4]); s[4]++ {
						fn(s, e.BoardWin(s))
					}
				}
			}
		}
	}
}
