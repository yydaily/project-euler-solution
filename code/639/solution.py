from math import isqrt

import numpy as np
from numba import njit

MOD = 10**9+7


@njit
def power_sums(q, row, choose, inv):
    row[0] = q % MOD
    x = (q+1) % MOD
    value = x
    for k in range(1, len(row)):
        value = value*x % MOD
        s = value-1
        for j in range(k):
            s -= choose[k+1, j]*row[j] % MOD
        row[k] = (s % MOD)*inv[k+1] % MOD


@njit
def visit(q, start, level, primes, weights, small, row, choose, inv):
    # q = floor(n/d); append a new prime to exponent at least two.
    if q >= len(small):
        power_sums(q, row, choose, inv)
        sums = row
    else:
        sums = small[q]
    total = 0
    for k in range(1, len(row)):
        total += sums[k]*weights[level, k] % MOD
    for i in range(start, len(primes)):
        p = primes[i]
        if p*p > q:
            break
        v = 1
        for k in range(1, len(row)):
            v = v*p % MOD
            factor = (v-v*v) % MOD
            weights[level+1, k] = weights[level, k]*factor % MOD
        child = q//(p*p)
        while child:
            total += visit(child, i+1, level+1, primes, weights, small, row, choose, inv)
            child //= p
    return total % MOD


def solve(n, degree):
    limit = isqrt(n)
    sieve = np.ones(limit+1, bool)
    sieve[:2] = False
    for p in range(2, isqrt(limit)+1):
        if sieve[p]:
            sieve[p*p::p] = False
    primes = np.flatnonzero(sieve)
    choose = np.zeros((degree+2, degree+2), np.int64)
    inv = np.zeros(degree+2, np.int64)
    choose[:, 0] = 1
    for i in range(1, degree+2):
        inv[i] = pow(i, -1, MOD)
        choose[i, 1:] = (choose[i-1, :-1]+choose[i-1, 1:]) % MOD

    small = np.zeros((10001, degree+1), np.int64)
    for q in range(1, len(small)):
        power_sums(q, small[q], choose, inv)
    weights = np.ones((16, degree+1), np.int64)
    row = np.empty(degree+1, np.int64)
    return visit(n, 0, 0, primes, weights, small, row, choose, inv)


if __name__ == "__main__":
    print(solve(10**12, 50))
