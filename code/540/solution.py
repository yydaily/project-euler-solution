import numpy as np
from numba import njit


@njit
def pairs(x):
    total = 0
    for a in range(2, int(x**0.5)+1, 2):
        b = int((x-a*a)**0.5)
        total += (b+1)//2
    return total


@njit
def solve(n):
    # Only odd common divisors can occur in an opposite-parity pair.
    limit = int((n//5)**0.5)
    # 2 is the unvisited marker, distinct from every Mobius value.
    mu = np.full(limit//2+1, 2, dtype=np.int8)
    mu[0] = 1
    for p in range(3, limit+1, 2):
        if mu[p//2] != 2:
            continue
        for i in range(p//2, len(mu), p):
            mu[i] = -1 if mu[i] == 2 else -mu[i]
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
