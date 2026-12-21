import numpy as np
from numba import njit

MOD = 998244353


@njit
def solve(n):
    even = np.zeros(n+1, dtype=np.int64)
    odd = np.zeros_like(even)
    even[0] = 1
    w = 2
    while w <= n:
        for i in range(w, n+1):
            even[i] = (even[i]+odd[i-w]) % MOD
            odd[i] = (odd[i]+even[i-w]) % MOD
        w *= 2
    f = even.copy()
    for i in range(1, n+1):
        f[i] = (f[i]+odd[i-1]) % MOD
    for w in (1, 2):
        for i in range(w, n+1):
            f[i] = (f[i]+f[i-w]) % MOD

    limit = 8*n
    phi = np.arange(limit+1)
    for p in range(2, limit+1):
        if phi[p] == p:
            for j in range(p, limit+1, p):
                phi[j] -= phi[j]//p
    for m in range(3, limit+1, 2):
        w = phi[m]//2
        while w <= n:
            for i in range(w, n+1):
                s = f[i]+f[i-w]
                f[i] = s-MOD if s >= MOD else s
            w *= 2
    return f[n]


if __name__ == "__main__":
    print(solve(10000))
