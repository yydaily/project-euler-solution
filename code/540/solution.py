import numpy as np
from numba import njit


@njit
def pairs(x):
    total = 0
    for a in range(1, int((x//2)**0.5)+1):
        b = int((x-a*a)**0.5)
        total += (b-a+1)//2
    return total


@njit
def solve(n):
    # Only odd common divisors can occur in an opposite-parity pair.
    limit = int((n//5)**0.5)
    mu = np.ones(limit//2+1, dtype=np.int8)
    composite = np.zeros_like(mu)
    for p in range(3, limit+1, 2):
        if composite[p//2]:
            continue
        for i in range(p//2, len(mu), p):
            mu[i] = -mu[i]
            composite[i] = 1
        for i in range(p*p//2, len(mu), p*p):
            mu[i] = 0

    total = last = count = 0
    for d in range(1, limit+1, 2):
        if not mu[d//2]:
            continue
        x = n//(d*d)
        if last != x:
            last, count = x, pairs(x)
        total += mu[d//2]*count
    return total


if __name__ == "__main__":
    print(solve(3141592653589793))
