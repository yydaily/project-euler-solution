from math import sqrt

import numpy as np
from numba import njit


@njit
def count(k):
    # Start from k+i, then replace prime factors by their conjugates.
    pairs = [(k, 1)]
    rest = (k*k+1)//2
    p = 5
    while rest > 1:
        if p*p > rest:
            p = rest
        if rest % p:
            p += 4
            continue
        e = 0
        while rest % p == 0:
            rest //= p
            e += 1
        a, b = p, k % p
        while b > p//b:
            a, b = b, a%b
        u, v = b, int(sqrt(p-b*b))
        assert u*u+v*v == p
        if (k*u+v) % p:
            v = -v
        for i in range(len(pairs)):
            x, y = pairs[i]
            for _ in range(e):
                a, b = (x*u+y*v)//p, (y*u-x*v)//p
                x, y = a*u+b*v, b*u-a*v
                pairs.append((x, y))
        p += 4
    hits = 0
    for x, y in pairs:
        if abs(x)%6 == 5 and abs(y)%6 == 5:
            hits += 1
    return (hits+1)//2


@njit
def solve(target):
    cutoff, block = 10000, 200000
    primes = []
    for p in range(5, cutoff, 4):
        for d in range(3, int(sqrt(p))+1, 2):
            if p % d == 0:
                break
        else:
            r = 1
            while (r*r+1) % p:
                r += 1
            inv = (p+1)//6 if p%6 == 5 else (5*p+1)//6
            primes.append((p, (1+r)*inv % p, (1-r)*inv % p))

    rest = np.empty(block, dtype=np.int64)
    ways = np.empty(block, dtype=np.int64)
    start = 1
    while True:
        for i in range(block):
            k = 6*(start+i)-1
            rest[i] = (k*k+1)//2
            ways[i] = 1
        for p, r, s in primes:
            for root in (r, s):
                for i in range((root-start)%p, block, p):
                    z, factor = rest[i]//p, 2
                    while z%p == 0:
                        z //= p
                        factor += 1
                    ways[i] *= factor
                    rest[i] = z
        for i in range(block):
            bound, z = ways[i], rest[i]
            while z >= cutoff:
                bound *= 2
                z //= cutoff
            if bound > 2*target:
                n = start+i
                if count(6*n-1) > target:
                    return n*(3*n-1)//2
        start += block


if __name__ == "__main__":
    print(solve(100))
