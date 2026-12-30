from math import isqrt
import numpy as np
from numba import njit

CUT = 1800


@njit
def rough(x, i, primes, table):
    if i == 0:
        return x
    if x < table.shape[1]:
        return table[i, x]
    p = primes[i-1]
    return rough(x, i-1, primes, table) - rough(x//p, i-1, primes, table)


@njit
def count(x, i, cap, primes, pi, mu, least, table):
    # At most two prime factors remain here, possibly equal.
    if i and primes[i-1] >= CUT:
        total = 1 + max(0, pi[x]-i)
        j = i
        while j < len(primes) and primes[j]**2 <= x:
            total += pi[x//primes[j]] - j
            j += 1
        return total

    # Count squarefree tails after the chosen repeated primes.
    total = rough(x, i, primes, table)
    for d in range(2, int(x**0.5)+1):
        if mu[d] and least[d] > i:
            total += mu[d]*rough(x//(d*d), i, primes, table)

    # Extend the repeated-prime prefix by one prime power.
    j = i
    while j < len(primes) and primes[j]**2 <= x:
        p = primes[j]
        remaining = x//(p*p)
        e = 2
        while remaining and e <= cap:
            total += count(remaining, j+1, e, primes, pi, mu, least, table)
            e += 1
            remaining //= p
        j += 1
    return total


@njit
def sieve(limit, root):
    pi = np.zeros(limit+1, np.int32)
    mu = np.ones(root+1, np.int8)
    least = np.zeros(root+1, np.int16)
    for p in range(2, limit+1):
        if pi[p] == 0:
            for j in range(p*p, limit+1, p):
                pi[j] = -1
            pi[p] = pi[p-1]+1
            for j in range(p, root+1, p):
                mu[j] = -mu[j]
                if not least[j]:
                    least[j] = min(CUT, pi[p])
            for j in range(p*p, root+1, p*p):
                mu[j] = 0
        else:
            pi[p] = pi[p-1]
    return pi, mu, least


def solve(n):
    root = isqrt(n)
    pi, mu, least = sieve(max(CUT, root, n//(CUT*CUT)), root)
    primes = np.flatnonzero(pi[1:root+1] > pi[:root]) + 1
    table = np.empty((1+pi[min(root, CUT-1)], 20000), np.int16)
    index = np.arange(table.shape[1])
    table[0] = index
    for i in range(1, len(table)):
        table[i] = table[i-1] - table[i-1, index//primes[i-1]]
    return count(n, 0, n.bit_length(), primes, pi, mu, least, table)


if __name__ == "__main__":
    print(solve(10**13))
