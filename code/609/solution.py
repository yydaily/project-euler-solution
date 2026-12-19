import numpy as np
from numba import njit

MOD = 10**9 + 7


@njit
def solve(n):
    composite = np.zeros(n+1, np.bool_)
    composite[0:2] = True
    for p in range(2, int(n**0.5)+1):
        if not composite[p]:
            for i in range(p*p, n+1, p):
                composite[i] = True
    primes = np.flatnonzero(~composite)
    pi = np.zeros(len(primes)+1, np.int32)
    for i in range(1, len(pi)):
        pi[i] = pi[i-1] + (not composite[i])

    counts = np.zeros(32, np.int64)
    for i in range(len(primes)):
        end = primes[i+1] if i+1 < len(primes) else n+1
        gap = end-primes[i]-1
        x, k = i+1, 0
        while x:
            k += composite[x]
            counts[k] += 1
            counts[k+1] += gap
            x = pi[x]

    product = 1
    for c in counts:
        if c > 0:
            product = product*(c % MOD) % MOD
    return product


if __name__ == "__main__":
    print(solve(10**8))
