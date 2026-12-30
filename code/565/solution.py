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
    next_index = np.zeros(root+1, dtype=np.int32)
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
            next_index[p] = j

        t, sigma = p, p+1
        while t <= n//p:
            t *= p
            sigma = (sigma+t) % 2017
            if sigma == 0:
                total += exact(n, t, p)
                assert t >= 12101
                if t <= n//12101:
                    small.append((t, p))

    # Keep the first unprocessed multiple of each prime between blocks.
    block = 1 << 20
    bad = np.empty(min(block, size), dtype=np.bool_)
    for lo in range(1, size+1, block):
        hi = min(lo+block, size+1)
        bad.fill(False)
        for p in range(3, root+1, 2):
            j = next_index[p]
            if j == 0:
                continue
            while j < hi:
                bad[j-lo] = True
                j += p
            next_index[p] = j
        for j in range(lo, hi):
            if not bad[j-lo]:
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
