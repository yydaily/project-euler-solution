import numpy as np
from numba import njit

MOD = 10**9 + 7


@njit
def solve(n):
    inv = np.ones(n + 1, np.int64)
    pairs = np.zeros(n + 1, np.int64)
    phi = np.arange(n + 1, dtype=np.int64)
    harmonic = swaps = 0
    for i in range(1, n + 1):
        if i > 1:
            inv[i] = MOD - MOD // i * inv[MOD % i] % MOD
        if i > 1 and phi[i] == i:
            for j in range(i, n+1, i):
                phi[j] -= phi[j] // i
        pairs[i] = (pairs[i-1] + 2 * harmonic * inv[i]) % MOD
        harmonic = (harmonic + inv[i]) % MOD
        if i % 2 == 0:
            swaps += inv[i]
    swaps %= MOD
    both = n - harmonic
    for d in range(1, n+1):
        term = phi[d] * inv[d] % MOD * inv[d] % MOD
        both = (both + term * pairs[n // d]) % MOD

    scale = inv[n] * inv[n-1] % MOD * ((MOD + 1) // 2) % MOD
    a = (n*(n-1) - both + swaps) % MOD * scale % MOD
    b = (n - n*harmonic + both - swaps) % MOD * scale % MOD * inv[n-2] % MOD
    rank = fact = 1
    for r in range(1, n):
        fact = fact * r % MOD
        rank = (rank + fact * r % MOD * ((a + (r-1)*b) % MOD)) % MOD
    fact = fact * n % MOD
    return fact * fact % MOD * rank % MOD


if __name__ == "__main__":
    print(solve(10**6))
