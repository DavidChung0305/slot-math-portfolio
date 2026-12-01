package engine

// WindowCounts counts each symbol visible in the window at every stop position.
// The reel wraps around: cell k of the window at stop p is reel[(p+k)%L].
// If wild is not "", each wild in the window is added to every symbol's count.
// Result: counts[p][j] = number of symbols[j] (plus wilds) seen at stop p.
func WindowCounts(reel, symbols []string, rows int, wild string) [][]int {
	L := len(reel)
	counts := make([][]int, L)
	for p := 0; p < L; p++ {
		counts[p] = make([]int, len(symbols))
		for k := 0; k < rows; k++ {
			cell := reel[(p+k)%L]
			for j, sym := range symbols {
				if cell == sym || (wild != "" && cell == wild) {
					counts[p][j]++
				}
			}
		}
	}
	return counts
}
