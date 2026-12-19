from math import isqrt
import numpy as np
from numba import njit

MOD = 10**9 + 7


@njit
def evaluate(n, root, factors):
    low = np.arange(root+1, dtype=np.int64)
    high = np.empty_like(low)
    for i in range(1, root+1):
        high[i] = (n//i) % MOD
    for p, weight in factors:
        for i in range(1, root+1):
            j = i*p
            v = high[j] if j <= root else low[n//j]
            high[i] = (high[i] - weight*v) % MOD
        for x in range(root, p-1, -1):
            low[x] = (low[x] - weight*low[x//p]) % MOD

    total = 0
    for i in range(1, root+1):
        extra = (low[i]-low[i-1]) * ((n//i-root) % MOD)
        total = (total + high[i] + extra) % MOD
    return total


def solve(m, n):
    factors = []
    scale = 1
    for p in range(2, m+1):
        if any(p % q == 0 for q in range(2, isqrt(p)+1)):
            continue
        e, x = 0, m
        while x:
            x //= p
            e += x
        scale = scale*((e+1)*(e+2)//2) % MOD
        factors.append((p, e*pow(e+2, -1, MOD) % MOD))
    return scale*evaluate(n, isqrt(n), np.array(factors, dtype=np.int64)) % MOD


if __name__ == "__main__":
    print(solve(200, 10**12))
