from math import isqrt

import numpy as np
from numba import njit

MOD = 10**9


@njit
def compute(n, root):
    size = root+n//(root+1)
    values = np.empty(size+1, np.int64)
    sums = np.empty(size+1, np.int64)
    for i in range(1, size+1):
        v = n//i if i <= size-root else size-i+1
        values[i] = v
        x = v % (2*MOD)
        sums[i] = (x*(x+1)//2-1) % MOD

    primes = []
    for p in range(2, root+1):
        before = sums[size+2-p]
        if sums[size+1-p] == before:
            continue
        primes.append(p)
        i = 1
        while values[i] >= p*p:
            q = values[i]//p
            j = i*p if q > root else size+1-q
            sums[i] = (sums[i]-p*(sums[j]-before)) % MOD
            i += 1

    # Reinsert composites by increasing quotient, smallest prime last.
    for p in primes[::-1]:
        before = sums[size+2-p]
        i = n//(p*p) if p*p > root else size+1-p*p
        while i > 0:
            q = values[i]//p
            j = i*p if q > root else size+1-q
            sums[i] = (sums[i]+sums[j]-before) % MOD
            i -= 1
    return sums[1]


def solve(n):
    return compute(n, isqrt(n))


if __name__ == "__main__":
    print(solve(201820182018))
