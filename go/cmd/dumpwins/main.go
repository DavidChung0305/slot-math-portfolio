// Command dumpwins writes the win (points) of every 30^5 base-game board as
// little-endian int32, in NumPy C order, for cross-checking with Python:
//
//	go run ./cmd/dumpwins ../config/game.json wins_go.bin
//	python -m sim.cross_check_go wins_go.bin
package main

import (
	"bufio"
	"encoding/binary"
	"fmt"
	"os"

	"slotmath/engine"
)

func main() {
	if len(os.Args) != 3 {
		fmt.Fprintln(os.Stderr, "usage: dumpwins <game.json> <out.bin>")
		os.Exit(2)
	}
	cfg, err := engine.LoadConfig(os.Args[1])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	f, err := os.Create(os.Args[2])
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	defer f.Close()
	w := bufio.NewWriter(f)

	var total int64
	n := 0
	var buf [4]byte
	engine.NewEngine(cfg).ForEachBoard(func(_ [5]int, win int) {
		binary.LittleEndian.PutUint32(buf[:], uint32(int32(win)))
		w.Write(buf[:])
		total += int64(win)
		n++
	})
	if err := w.Flush(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Printf("boards %d, total points %d, base RTP %.7f\n",
		n, total, float64(total)/float64(n)/float64(cfg.Bet))
}
