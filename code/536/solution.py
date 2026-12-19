from math import gcd

import numpy as np
from numba import njit


@njit
def search(limit, a, period, start, primes, prime):
    # Append an unknown final prime r. Solve a*r = -3 (mod period).
    g = gcd(a, period)
    if 3 % g:
        return 0
    step = period//g
    end = min(limit//a, a+4)
    total = 0
    lower = primes[start]
    if lower <= end:
        u, v, x, y = a//g, step, 1, 0
        while v:
            x, y = y, x-(u//v)*y
            u, v = v, u % v
        r = lower + (-(3//g)*x-lower) % step
        while r <= end:
            if (a+3) % (r-1) == 0 and prime[r]:
                total += a*r
            r += step

    for j in range(start, len(primes)-1):
        p = primes[j]
        if p*p > limit//a:
            break
        new_period = period//gcd(period, p-1)*(p-1)
        total += search(limit, a*p, new_period, j+1, primes, prime)
    return total


@njit
def solve(n):
    size = int(n**0.5)+10
    prime = np.ones(size, dtype=np.bool_)
    prime[:2] = False
    for p in range(2, int(size**0.5)+1):
        if prime[p]:
            prime[p*p::p] = False
    primes = np.append(np.nonzero(prime)[0], size)
    return 3 + search(n, 1, 1, 1, primes, prime)


if __name__ == "__main__":
    print(solve(10**12))
