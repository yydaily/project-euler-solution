import numpy as np
from numba import njit

MOD = 1111124111


@njit
def solve(n):
    coeff = np.zeros(n + 1, dtype=np.int64)
    prev, term = 0, 1
    for k in range(1, n + 1):
        for j in range(k, n + 1, k):
            coeff[j] += term
        prev, term = term, (prev - term) % MOD

    half = MOD // 2
    for i in range(1, n + 1):
        coeff[i] = (coeff[i] + half) % MOD - half

    f = np.zeros(n + 1, dtype=np.int64)
    f[0] = 1
    for i in range(1, n + 1):
        acc = 0
        for start in range(0, i, 24):
            for j in range(start, min(start + 24, i)):
                acc += f[j] * coeff[i-j]
            acc %= MOD
        f[i] = acc if acc <= half else acc - MOD
    return f[n] % MOD


if __name__ == "__main__":
    print(solve(100000))
