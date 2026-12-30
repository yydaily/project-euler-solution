from math import isqrt
import numpy as np
from numba import njit


@njit
def divisor_sum(n, small):
    if n < len(small):
        return small[n]
    root = int(n**0.5)
    while (root+1)*(root+1) <= n:
        root += 1
    while root*root > n:
        root -= 1
    total = 0
    for i in range(1, root+1):
        total += n//i
    return 2*total-root*root


@njit
def visit(bound, start, primes, small):
    result = divisor_sum(bound, small)
    for i in range(start, len(primes)):
        p = primes[i]
        if p*p > bound:
            break
        q = bound//(p*p)
        weight = 1
        while q:
            if q < p:
                result += weight*small[q]
                break
            result += weight*visit(q, i+1, primes, small)
            weight *= 2
            q //= p
    return result


@njit
def tables(root):
    sieve = np.ones(root+1, np.bool_)
    sieve[:2] = False
    for p in range(2, root+1):
        if sieve[p] and p*p <= root:
            sieve[p*p::p] = False
    size = min(root, 1_000_000)
    small = np.zeros(size+1, np.int64)
    i = 1
    while i*i <= size:
        small[i*i] += 1
        for j in range(i*i+i, size+1, i):
            small[j] += 2
        i += 1
    return np.flatnonzero(sieve), np.cumsum(small)


def solve(n):
    primes, small = tables(isqrt(n))
    return visit(n, 0, primes, small)


if __name__ == "__main__":
    print(solve(10**14))
