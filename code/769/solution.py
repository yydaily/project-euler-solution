import numpy as np
from numba import njit


@njit
def root(n):
    r = int(np.sqrt(n))
    if r*r > n:
        return r-1
    return r + int((r+1)*(r+1) <= n)


@njit
def count(bound, special, mu):
    total = 0
    # On the special branch 5q-2p is a positive multiple of 13.
    first = 9 if special else 1
    for d in range(1, root(bound//(2*first*first))+1):
        if mu[d] == 0 or (special and d % 13 == 0):
            continue
        limit = bound // (d*d)
        subtotal = 0
        for q in range(first, root(limit//2)+1):
            if special and q % 13 == 0:
                continue
            lo = root(3*q*q)
            disc = 13*q*q - 4*limit
            gap = 1 if disc <= 0 else 1 + root(disc-1)
            hi = (5*q-gap)//2
            if hi <= lo:
                continue
            if special:
                subtotal += (hi+4*q)//13 - (lo+4*q)//13
            else:
                subtotal += hi-lo
        total += mu[d]*subtotal
    return total


@njit
def solve(n):
    if n < 3:
        return 0
    size = root(n//2)
    mu = np.full(size+1, 2, dtype=np.int8)
    mu[1] = 1
    for p in range(2, size+1):
        if mu[p] != 2:
            continue
        for j in range(p, size+1, p):
            mu[j] = -1 if mu[j] == 2 else -mu[j]
        for j in range(p*p, size+1, p*p):
            mu[j] = 0
    return count(n, False, mu) - count(n, True, mu) + count(13*n, True, mu)


if __name__ == "__main__":
    print(solve(10**14))
