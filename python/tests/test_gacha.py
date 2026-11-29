from pathlib import Path

import numpy as np
import pytest

from gacha.model import load_config, pull_pmf, pull_rates, simulate_pulls, theory_moments

CONFIG = Path(__file__).resolve().parents[2] / "config" / "gacha.json"


@pytest.fixture(scope="module")
def cfg():
    return load_config(CONFIG)


def test_pull_rates_boundaries(cfg):
    """Hand-computed from the spec (not from gacha.json): catches config errors."""
    p = pull_rates(cfg)
    assert len(p) == 90
    assert p[72] == pytest.approx(0.006)   # pull 73
    assert p[73] == pytest.approx(0.066)   # pull 74: first +6%
    assert p[74] == pytest.approx(0.126)   # pull 75
    assert p[89] == 1.0                    # pull 90: capped at 1


def test_pmf_sums_to_one_and_mean_matches_excel(cfg):
    """Excel Gacha!D92 = 1 and C92 = 62.2973 (second calculation path: catches calc errors)."""
    pmf = pull_pmf(cfg)
    assert pmf.sum() == pytest.approx(1.0)
    reach = np.concatenate(([1.0], np.cumprod(1 - pull_rates(cfg))[:-1]))
    mean, sd = theory_moments(cfg)
    assert mean == pytest.approx(reach.sum())        # sum n*P(X=n) == sum P(X>=n)
    assert mean == pytest.approx(62.2973, abs=1e-4)
    assert sd == pytest.approx(24.3123, abs=1e-4)


def test_simulate_range(cfg):
    X = simulate_pulls(cfg, 10_000, 1)
    assert X.min() >= 1 and X.max() <= 90


def test_simulate_mean_within_4_se(cfg):
    """Fixed seed; 4 SE keeps false failures ~1/15,800 (1.96 would fail 1 in 20)."""
    n = 100_000
    X = simulate_pulls(cfg, n, 2026)
    mean, sd = theory_moments(cfg)
    assert abs(X.mean() - mean) < 4 * sd / np.sqrt(n)
