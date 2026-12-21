import numpy as np
from numba import njit

MOD = 1_000_000_007


@njit
def solve(n):
    if n % 2:
        return 0
    m = n//2
    a = np.zeros(m+1, dtype=np.int64)
    f = np.zeros_like(a)
    inv = np.ones_like(a)
    a[0] = f[0] = 1
    even, odd, scale = 1, 0, 1
    for i in range(1, m+1):
        if i > 1:
            inv[i] = MOD - MOD//i * inv[MOD % i] % MOD
        even = (2*i-1)*(even+odd) % MOD
        odd = 2*i*(even+odd) % MOD
        scale = scale*inv[i] % MOD * ((MOD+1)//2) % MOD
        a[i] = even*scale % MOD
        total = 0
        for j in range(1, i+1):
            total += a[j]*f[i-j]
            if j % 8 == 0:
                total %= MOD
        f[i] = ((even+odd)*scale - total) % MOD
    return f[m]


if __name__ == "__main__":
    print(solve(50000))
