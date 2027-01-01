import numpy as np
from numba import njit

MOD = 10**9 + 7


@njit
def solve(n):
    if n == 1:
        return 1
    inv = np.ones(n+1, np.int32)
    phi = np.arange(n//2+1, dtype=np.int32)
    fact, fact_sum, swaps = 1, 0, 0
    for i in range(2, n+1):
        inv[i] = MOD - MOD//i * inv[MOD%i] % MOD
        if i <= n//2 and phi[i] == i:
            for j in range(i, n//2+1, i):
                phi[j] -= phi[j]//i
        if i % 2 == 0:
            swaps += inv[i]
        fact = fact*i % MOD
        if i < n:
            fact_sum += fact
    swaps %= MOD

    harmonic = pairs = both = i = 0
    for d in range(n//2, 0, -1):
        limit = n//d
        while i < limit:
            i += 1
            pairs = (pairs + 2*harmonic*inv[i]) % MOD
            harmonic = (harmonic + inv[i]) % MOD
        term = phi[d] * inv[d] % MOD * inv[d] % MOD
        both = (both + term*pairs) % MOD
    both = (both + n - harmonic) % MOD
    scale = inv[n] * inv[n-1] % MOD * ((MOD+1)//2) % MOD
    a = (n*(n-1) - both + swaps) % MOD * scale % MOD
    b = (n - n*harmonic + both - swaps) % MOD * scale % MOD * inv[n-2] % MOD if n > 2 else 0
    coeff = ((n-2)*fact - fact_sum) % MOD
    rank = (1 + (fact-1)*a + coeff*b) % MOD
    return fact*fact % MOD * rank % MOD


if __name__ == "__main__":
    print(solve(10**6))
