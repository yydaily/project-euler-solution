from math import isqrt
import numpy as np
from numba import njit


@njit
def visit(primes, n, start, a, b, c):
    total = n*a
    for i in range(start, len(primes)):
        p = primes[i]
        if p > n:
            break
        if p % 3 == 1:
            total += visit(primes, n//p, i+1, c-a, a-b, b-c)
        else:
            total += visit(primes, n//p, i+1, b-a, c-b, a-c)
    return total


def solve(n, bound):
    primes = np.array([p for p in range(2, bound+1)
                       if p != 3 and all(p % j for j in range(2, isqrt(p)+1))],
                      dtype=np.int64)
    return visit(primes, n, 0, 1, 0, 0)


if __name__ == "__main__":
    print(solve(1000000000000000000, 120))
