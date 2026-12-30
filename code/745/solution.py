from math import isqrt

import numpy as np
from numba import njit

MOD = 1_000_000_007


@njit
def count(n, bound):
    cut = min(bound, int(n**0.4)+1)
    jordan = np.arange(cut + 1, dtype=np.int64)
    jordan *= jordan
    for p in range(2, cut + 1):
        square = p*p
        if jordan[p] == square:
            for j in range(p, cut + 1, p):
                jordan[j] -= jordan[j] // square
    total = 0
    for d in range(1, cut + 1):
        total += jordan[d] * (n // (d*d)) % MOD
        jordan[d] = (jordan[d-1]+jordan[d]) % MOD

    # For d > cut, collect all weights with t*d^2 <= n by prefix sums.
    size = n // ((cut+1)*(cut+1))
    large = np.zeros(size+1, dtype=np.int64)
    for t in range(size, 0, -1):
        x = int((n//t)**0.5)
        value = x*(x+1) % MOD*(2*x+1) % MOD*166666668 % MOD
        i = 2
        while i <= x:
            q = x // i
            last = x // q
            sub = jordan[q] if q <= cut else large[t*i*i]
            value -= (last-i+1)*sub
            i = last+1
        large[t] = value % MOD
        total += large[t] - jordan[cut]
    return total % MOD


def solve(n):
    return count(n, isqrt(n))


if __name__ == "__main__":
    print(solve(10**14))
