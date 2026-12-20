from math import isqrt

import numpy as np
from numba import njit

MOD = 1_000_000_007


@njit
def count(n, r):
    small = np.arange(r + 1, dtype=np.int64) - 1
    large = np.zeros(r + 1, dtype=np.int64)
    for i in range(1, r + 1):
        large[i] = n // i - 1
    total = 0
    for p in range(2, r + 1):
        before = small[p - 1]
        if small[p] == before:
            continue
        q = n // p
        while q:
            total += (q % MOD) * ((n - q) % MOD) % MOD
            q //= p
        end = min(r, n // (p * p))
        split = min(end, r // p)
        for i in range(1, split + 1):
            large[i] -= large[i * p] - before
        for i in range(split + 1, end + 1):
            large[i] -= small[n // (i * p)] - before
        for x in range(r, p * p - 1, -1):
            small[x] -= small[x // p] - before
    previous = small[r]
    for i in range(r, 0, -1):
        total += (large[i] - previous) % MOD * i % MOD * ((n - i) % MOD) % MOD
        previous = large[i]
    return 2 * total % MOD


def solve(n):
    return count(n, isqrt(n))


if __name__ == "__main__":
    print(solve(10**12))
