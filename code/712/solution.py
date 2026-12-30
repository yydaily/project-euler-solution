from math import isqrt, sqrt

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
        # For large i, update each block with the same quotient together.
        quotient = n // p
        stop = min(end, int(2*sqrt(quotient)))
        for i in range(split + 1, stop + 1):
            large[i] -= small[quotient // i] - before
        i = stop + 1
        while i <= end:
            k = quotient // i
            last = min(end, quotient // k)
            delta = small[k] - before
            for j in range(i, last + 1):
                large[j] -= delta
            i = last + 1
        high = r
        for k in range(r // p, p - 1, -1):
            delta = small[k] - before
            for j in range(k*p, high + 1):
                small[j] -= delta
            high = k*p - 1
    previous = small[r]
    for i in range(r, 0, -1):
        total += (large[i] - previous) % MOD * i % MOD * ((n - i) % MOD) % MOD
        previous = large[i]
    return 2 * total % MOD


def solve(n):
    return count(n, isqrt(n))


if __name__ == "__main__":
    print(solve(10**12))
