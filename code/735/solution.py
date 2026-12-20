from math import isqrt

import numpy as np
from numba import njit


@njit
def triples(x):
    total = 0
    b = 1
    while b*b*b <= x:
        q = x // b
        s = int(q**0.5)
        for a in range(b, s + 1):
            total += ((q // a + 1) // 2) * (1 + int(a >= 2*b))
        cut = max(s, 2*b - 1)
        for t in range(1, s + 1, 2):
            top = q // t
            total += top - s + max(0, top - cut)
        b += 1

    # For larger b, the odd factor t must be small.
    for t in range(1, x // (b*b) + 1, 2):
        q = x // t
        for j in range(b, int(q**0.5) + 1):
            top = q // j
            total += top - j + 1 + max(0, top - 2*j + 1)
    return total


@njit
def count(n, r):
    mu = np.ones(r + 1, dtype=np.int32)
    for p in range(3, r + 1, 2):
        if mu[p] != 1:
            continue
        for j in range(p, r + 1, 2*p):
            mu[j] *= -p
        for j in range(p*p, r + 1, 2*p*p):
            mu[j] = 0
    total = 0
    for k in range(1, r + 1, 2):
        if mu[k]:
            term = triples(n // (k*k))
            total += term if mu[k] > 0 else -term
    return total


def solve(n):
    return count(n, isqrt(n))


if __name__ == "__main__":
    print(solve(10**12))
