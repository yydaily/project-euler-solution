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
        # If even p cubed is too large, only p squared can contribute.
        rest = n//power
        if rest < p:
            total += (3 if p == 2 else p-1)*rest
            continue
        previous = 1
        e = 2
        while True:
            current = power if e % p == 0 else power//p
            if current > previous:
                tail = rest if rest < p*p else subtotal(rest, primes, i+1)
                total += (current-previous)*tail
            if rest < p:
                break
            power *= p
            rest = n//power
            previous = current
            e += 1
    return total


def solve(n):
    limit = isqrt(n)
    if limit < 2:
        return n-1
    sieve = np.ones((limit+1)//2, dtype=np.bool_)
    for p in range(3, isqrt(limit)+1, 2):
        if sieve[p//2]:
            sieve[p*p//2::p] = False
    # Index zero is reserved for the only even prime.
    primes = np.flatnonzero(sieve)
    primes *= 2
    primes += 1
    primes[0] = 2
    return subtotal(n, primes, 0)-1


if __name__ == "__main__":
    print(solve(5*10**15))
