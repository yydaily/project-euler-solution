import numpy as np
from numba import njit


@njit
def multiples(n, a):
    t = n//a
    return a*(t*(t+1)//2)


@njit
def exact(n, t, p):
    value = multiples(n, t)
    if t <= n//p:
        value -= multiples(n, t*p)
    return value


@njit
def solve(n):
    root = int(n**0.5)
    composite = np.zeros(root+1, dtype=np.bool_)
    # Candidate primes of exponent one are 4034*j-1.
    size = (n+1)//4034
    bad = np.zeros(size+1, dtype=np.bool_)
    small = []
    total = 0
    for p in range(2, root+1):
        if composite[p]:
            continue
        composite[p*p::p] = True
        if 4034 % p:
            j = (p*p+4034)//4034
            u, v, x, y = 4034, p, 1, 0
            while v:
                x, y = y, x-u//v*y
                u, v = v, u % v
            j += (x-j) % p
            bad[j::p] = True

        t, sigma = p, p+1
        while t <= n//p:
            t *= p
            sigma = (sigma+t) % 2017
            if sigma == 0:
                total += exact(n, t, p)
                assert t >= 12101
                if t <= n//12101:
                    small.append((t, p))

    for j in range(1, size+1):
        if not bad[j]:
            p = 4034*j-1
            assert p >= 12101
            total += exact(n, p, p)
            if p <= n//12101:
                small.append((p, p))

    # Three qualifying prime powers cannot fit below the limit.
    for i in range(len(small)):
        t, p = small[i]
        for j in range(i):
            u, q = small[j]
            if p == q or t*u > n:
                continue
            total -= exact(n, t*u, p)
            if t*u <= n//q:
                total += exact(n, t*u*q, p)
    return total


if __name__ == "__main__":
    print(solve(10**11))
