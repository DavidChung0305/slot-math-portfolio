import json

import numpy as np


def load_config(path):
    """Read gacha.json and return it as a dict."""
    with open(path, encoding="utf-8") as f:
        return json.load(f)


def pull_rates(cfg):
    """Return p_n for n = 1..hard_pity, shape (hard_pity,)."""
    n = np.arange(1, cfg["hard_pity"] + 1)
    soft = cfg["base_rate"] + cfg["soft_pity_step"] * (n - cfg["soft_pity_start"] + 1)
    p = np.where(n < cfg["soft_pity_start"], cfg["base_rate"], soft)
    return np.minimum(1.0, p)


def simulate_pulls(cfg, n_players, seed):
    """Simulate n_players players pulling until first SSR. Return X, shape (n_players,), int."""
    rng = np.random.default_rng(seed)
    p = pull_rates(cfg)
    U = rng.random((n_players, len(p)))
    hit = U < p
    return np.argmax(hit, axis=1) + 1


def pull_pmf(cfg):
    """Return P(X = n) for n = 1..hard_pity (theory; same as Excel Gacha column D)."""
    p = pull_rates(cfg)
    reach = np.concatenate(([1.0], np.cumprod(1 - p)[:-1]))  # P(X >= n)
    return reach * p


def theory_moments(cfg):
    """Return (mean, sd) of X in pulls."""
    pmf = pull_pmf(cfg)
    n = np.arange(1, len(pmf) + 1)
    mean = (n * pmf).sum()
    sd = np.sqrt((n * n * pmf).sum() - mean**2)
    return mean, sd
