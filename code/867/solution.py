from functools import lru_cache
import numpy as np

MOD = 10**9+7


def independent(rows):
    if not rows:
        return 1
    # Mirror the two halves around their common middle row.
    symmetric = len(rows) % 2 == 1 and rows == rows[::-1]
    if symmetric:
        rows = rows[:len(rows)//2+1]
    width = rows[0]
    mask = np.arange(1 << width)
    dp = ((mask & (mask << 1)) == 0).astype(np.int64)
    for new in rows[1:]:
        # Subset sums of the previous row.
        for bit in range(width):
            blocks = dp.reshape(-1, 2, 1 << bit)
            blocks[:, 1] += blocks[:, 0]
        mask = np.arange(1 << new)
        blocked = mask | (mask >> 1 if new > width else mask << 1)
        dp = dp[(~blocked) & ((1 << width)-1)] % MOD
        dp[mask & (mask << 1) != 0] = 0
        width = new
    if symmetric:
        dp = dp*dp % MOD
    return int(dp.sum() % MOD)


@lru_cache(None)
def peel(u, v):
    if not v:
        return independent(list(range(u, 2*u))+list(range(2*u-2, u-1, -1)))
    total = int(u == v == 1)
    for w in range(u):
        corner = independent(range(u-2, w-1, -1))
        total += pow(corner, 6, MOD)*peel(v, w)
    return total % MOD


def solve(n):
    return (2*peel(n, n)-(n == 1)) % MOD


if __name__ == "__main__":
    print(solve(10))
