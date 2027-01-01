from math import isqrt

import numpy as np
from numba import njit


@njit
def triangle(t, b):
    # Sum floor((t-9*x)/b) for x >= 1 by residue modulo 5.
    total = 0
    for x in range(1, 6):
        if 9*x > t:
            break
        count = (t-9*x)//45 + 1
        total += count*((t-9*x)//b) - (45//b)*(count*(count-1)//2)
    return total


@njit
def sector(t, bound, small, large):
    total = triangle(t, 5) - triangle(t, 15)
    r = int(np.sqrt(t))
    for d in range(2, r+1):
        if d % 3:
            q = t//d
            total -= small[q] if q < len(small) else large[bound//q]
    for q in range(14, t//(r+1)+1):
        hi, lo = t//q, t//(q+1)
        total -= (hi-hi//3-lo+lo//3)*small[q]
    return total


@njit
def compute(bound, r):
    small = np.zeros(r+1, dtype=np.int64)
    large = np.zeros(r+1, dtype=np.int64)
    # Sieve exact values of 9*x + 5*y, then form prefix counts.
    previous = 0
    for t in range(14, r+1):
        if t % 3 == 0:
            continue
        count = triangle(t, 5) - triangle(t, 15)
        small[t] += count - previous
        previous = count
        for d in range(2, r//t+1):
            if d % 3:
                small[d*t] -= small[t]
    for t in range(14, r+1):
        small[t] += small[t-1]
    for i in range(r, 0, -1):
        if i % 3:
            large[i] = sector(bound//i, bound, small, large)
    return 4*large[1]+2


def solve(n):
    bound = 3*(n+2)//2
    return compute(bound, isqrt(bound))


if __name__ == "__main__":
    print(solve(10**9))
