"""Theory vs simulation for gacha pulls: python -m gacha.compare"""
from pathlib import Path

import numpy as np

from gacha.model import load_config, pull_pmf, simulate_pulls, theory_moments

CONFIG = Path(__file__).resolve().parents[2] / "config" / "gacha.json"
N, SEED = 100_000, 2026
BINS = [(1, 20), (21, 50), (51, 73), (74, 80), (81, 90)]


def main():
    cfg = load_config(CONFIG)
    pmf = pull_pmf(cfg)
    X = simulate_pulls(cfg, N, SEED)
    mean, sd = theory_moments(cfg)

    se = sd / np.sqrt(N)
    print(f"mean  theory {mean:.3f}  sim {X.mean():.3f}  SE {se:.4f}  z {(X.mean() - mean) / se:+.2f}")
    print(f"sd    theory {sd:.3f}  sim {X.std():.3f}")
    print()
    print("| 區間（抽） | 理論 | 模擬 | 差距 | SE | z | 通過 |")
    print("|---|---|---|---|---|---|---|")
    for lo, hi in BINS:
        q = pmf[lo - 1:hi].sum()
        q_hat = ((X >= lo) & (X <= hi)).mean()
        se_q = np.sqrt(q * (1 - q) / N)
        z = (q_hat - q) / se_q
        ok = "✓" if abs(z) < 1.96 else "✗"
        print(f"| {lo}–{hi} | {q:.2%} | {q_hat:.2%} | {q_hat - q:+.2%} | {se_q:.2%} | {z:+.2f} | {ok} |")


if __name__ == "__main__":
    main()
