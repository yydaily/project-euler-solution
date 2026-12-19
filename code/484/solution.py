import numpy as np
from math import isqrt
from numba import njit


@njit
def subtotal(n, primes, start):
    total = n  # empty product
    for i in range(start, len(primes)):
        p = primes[i]
        power = p*p
        if power > n:
            break
        previous = 1
        e = 2
        while True:
            rest = n//power
            current = power if e % p == 0 else power//p
            if current > previous:
                total += (current-previous)*subtotal(rest, primes, i+1)
            if rest < p:
                break
            power *= p
            previous = current
            e += 1
    return total


def solve(n):
    limit = isqrt(n)
    sieve = np.ones(limit+1, dtype=np.bool_)
    sieve[:2] = False
    for p in range(2, isqrt(limit)+1):
        if sieve[p]:
            sieve[p*p::p] = False
    return subtotal(n, np.flatnonzero(sieve), 0)-1


if __name__ == "__main__":
    print(solve(5*10**15))
