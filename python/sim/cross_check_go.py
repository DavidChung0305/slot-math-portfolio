"""Compare every 30^5 board win from the Go engine with python/slotmath.

Usage (from python/):
    cd ../go && go run ./cmd/dumpwins ../config/game.json <tmp>/wins_go.bin
    cd ../python && python -m sim.cross_check_go <tmp>/wins_go.bin
"""
import sys
from pathlib import Path

import numpy as np

from slotmath.exact import all_board_wins, load_config

CONFIG = Path(__file__).resolve().parents[2] / "config" / "game.json"


def main(path):
    config = load_config(CONFIG)
    py = all_board_wins(config).ravel()          # C order: reel 1 slowest, same as Go
    go = np.fromfile(path, dtype="<i4")
    if go.size != py.size:
        print(f"size differs: Go {go.size}, Python {py.size}")
        return 1
    diff = np.flatnonzero(go != py)
    print(f"boards compared: {py.size:,}")
    print(f"total points   : Go {go.sum(dtype=np.int64):,}  Python {py.sum():,}")
    if diff.size:
        shape = [len(r) for r in config["reels"]]
        for k in diff[:5]:
            stops = np.unravel_index(k, shape)
            print(f"  differs at stops {list(map(int, stops))}: Go {go[k]}, Python {py[k]}")
        print(f"MISMATCH: {diff.size:,} boards differ")
        return 1
    print("all boards identical")
    return 0


if __name__ == "__main__":
    sys.exit(main(sys.argv[1]))
