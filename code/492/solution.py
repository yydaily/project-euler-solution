from math import isqrt
import numpy as np
from numba import njit


@njit
def residue(p, n):
    # The two roots are either in F_p or exchanged by Frobenius.
    split = p % 13 in (1, 3, 4, 9, 10, 12)
    period = p-1 if split else p+1
    exponent, base, k = 1, 2, n-1
    while k:
        if k & 1:
            exponent = exponent*base % period
        base = base*base % period
        k //= 2

    # Maintain the consecutive traces V(j) and V(j+1).
    a, b, bit = 2, 11, 1
    while bit <= exponent:
        bit *= 2
    while bit > 1:
        bit //= 2
        cross = (a*b-11) % p
        if exponent & bit:
            a, b = cross, (b*b-2) % p
        else:
            a, b = (a*a-2) % p, cross
    inv6 = (5*p+1)//6 if p % 6 == 1 else (p+1)//6
    return (a-5)*inv6 % p


@njit
def accumulate(primes, n):
    total = 0
    for p in primes:
        total += residue(p, n)
    return total


def solve(x, y, n):
    limit = isqrt(x+y)
    small = np.ones(limit+1, dtype=np.bool_)
    segment = np.ones(y+1, dtype=np.bool_)
    for p in range(2, limit+1):
        if small[p]:
            small[p*p::p] = False
            segment[(-x) % p::p] = False
    return accumulate(np.flatnonzero(segment)+x, n)


if __name__ == "__main__":
    print(solve(10**9, 10**7, 10**15))
