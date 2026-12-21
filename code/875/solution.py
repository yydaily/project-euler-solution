import numpy as np
from numba import njit

MOD = 1001961001


@njit
def solve(n):
    phi = np.arange(n + 1, dtype=np.int32)
    for p in range(2, n + 1):
        if phi[p] == p:
            for i in range(p, n + 1, p):
                phi[i] -= phi[i] // p

    total = powers = m = 0
    for d in range(n, 0, -1):
        if d % 4 == 2:
            continue
        while m < n // d:
            m += 1
            square = m * m % MOD
            cube = square * m % MOD
            powers = (powers + cube * cube % MOD * m) % MOD
        factor = phi[d] * d % MOD * d % MOD * d % MOD
        if d % 4 == 0:
            factor = factor * 16 % MOD
        total = (total + factor * powers) % MOD
    return total


if __name__ == "__main__":
    print(solve(12345678))
