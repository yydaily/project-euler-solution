from math import isqrt

import numpy as np
from numba import njit

MOD = 2*977676779


@njit
def weighted(n, start, k, primes):
    total = n % MOD
    for i in range(start, len(primes)):
        p = primes[i]
        if p*p > n:
            break
        q = n//(p*p)
        e, prev = 2, 1
        while q:
            if (e-1) % k:
                h = prev*(p-1) % MOD
                prev = prev*p % MOD
                sub = q if q < p*p else weighted(q, i+1, k, primes)
                total = (total+h*(sub % MOD)) % MOD
            q //= p
            e += 1
    return total


def solve(n):
    limit = isqrt(n)
    sieve = np.ones(limit+1, dtype=np.bool_)
    sieve[:2] = False
    for p in range(2, isqrt(limit)+1):
        if sieve[p]:
            sieve[p*p::p] = False
    primes = np.flatnonzero(sieve)
    end = (n.bit_length()-1) | 1
    count = (n+1)//2
    doubled = count*n*(n+1)//2
    for k in range(1, end+1, 2):
        copies = 1 if k < end else count-k//2
        doubled -= copies*weighted(n, 0, k, primes)
    return (doubled % MOD)//2


if __name__ == "__main__":
    print(solve(33557799775533))
