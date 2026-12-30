from math import sqrt

import numpy as np
from numba import njit


@njit
def triples(n):
    # For each odd x, count ordered positive (y,z) by the two-square theorem.
    limit = int(sqrt(n//2))
    sieve = np.ones(limit+1, np.bool_)
    sieve[:3] = False
    sieve[4::2] = False
    for p in range(3, int(sqrt(limit))+1, 2):
        if sieve[p]:
            sieve[p*p::2*p] = False
    primes = np.nonzero(sieve)[0]
    total = 0
    for x in range(1, int(sqrt(n))+1, 2):
        t = (n-x*x)//2
        ways = 1
        for p in primes:
            if p*p > t:
                break
            if t % p:
                continue
            e = 0
            while t % p == 0:
                t //= p
                e += 1
            if p % 4 == 1:
                ways *= e+1
            elif e % 2:
                ways = 0
                break
        if t > 1:
            ways *= 2 if t % 4 == 1 else 0
        total += ways
    return total


def solve(n):
    m = 8*n+3
    k = 0
    while m % 9 == 0:
        m //= 9
        k += 1
    count = triples(m)
    primitive = count * (3, 4, 2)[m % 3]
    for _ in range(k):
        count += primitive
        primitive *= 3
    return count


if __name__ == "__main__":
    print(solve(17526*10**9))
