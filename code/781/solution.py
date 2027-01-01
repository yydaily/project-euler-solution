import numpy as np
from numba import njit

MOD = 1_000_000_007


@njit
def solve(n):
    if n % 2:
        return 0
    m = n//2
    if m == 0:
        return 1
    f = np.zeros(m+1, dtype=np.int64)
    f[1] = 1
    previous = 0
    for k in range(1, m):
        half = 0
        for j in range(1, (k+1)//2):
            half += f[j]*f[k-j]
            if j % 8 == 0:
                half %= MOD
        square = 2*(half % MOD)
        if k % 2 == 0:
            square += f[k//2]*f[k//2]
        f[k+1] = ((2*k+3)*f[k] + square - previous) % MOD
        previous = (f[k] + square) % MOD
    return f[m]


if __name__ == "__main__":
    print(solve(50000))
