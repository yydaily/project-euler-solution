from math import isqrt

import numpy as np
from numba import njit

MOD = 1_000_000_007


@njit
def count(n, bound):
    jordan = np.arange(bound + 1, dtype=np.int64)
    jordan *= jordan
    for p in range(2, bound + 1):
        square = p*p
        if jordan[p] == square:
            for j in range(p, bound + 1, p):
                jordan[j] -= jordan[j] // square
    total = 0
    for d in range(1, bound + 1):
        total += jordan[d] * (n // (d*d)) % MOD
    return total % MOD


def solve(n):
    return count(n, isqrt(n))


if __name__ == "__main__":
    print(solve(10**14))
