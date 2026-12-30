"""Enumerate primitive directions in vectorized rows. Requires NumPy."""
from math import isqrt

import numpy as np


def count(limit):
    cap = isqrt(limit)
    bound = isqrt(cap)
    factor = [0] * (bound + 1)
    for p in range(2, bound + 1):
        if not factor[p]:
            for k in range(p, bound + 1, p):
                factor[k] = p

    total = 0
    for m in range(1, bound + 1):
        last = min(2*m - 1, isqrt(cap - m*m))
        keep = np.zeros(last + 1, dtype=bool)
        # The strict ratio bounds give 3n < m or m < n < 2m.
        keep[1 + m%2 : (m-1)//3 + 1 : 2] = True
        keep[m+1::2] = True
        keep[2*m % 5::5] = False
        k = m
        while k > 1:
            p = factor[k]
            keep[::p] = False
            while k % p == 0:
                k //= p
        n = np.flatnonzero(keep)
        u = m*m - n*n
        v = 2*m*n
        base = abs((2*u - v) * (u + 2*v)) // 2
        total += int((limit // base).sum())
    return total


if __name__ == "__main__":
    print(count(10**17))
