from math import isqrt
import numpy as np
from numba import njit


@njit
def solve(limit, root):
    # Index i represents 2*i+1. The value 2 marks an untouched number.
    size = (root+1)//2
    mu = np.full(size, 2, np.int8)
    coeff = np.ones(size, np.int8)
    mu[0] = 1
    for i in range(1, size):
        if mu[i] != 2:
            continue
        p = 2*i+1
        extra = 1 if p % 4 == 3 else 0
        for j in range(i, size, p):
            prev = 1 if mu[j] == 2 else mu[j]
            coeff[j] = -coeff[j] + extra*prev
            mu[j] = -prev
        if p*p <= root:
            for j in range(p*p//2, size, p*p):
                coeff[j] = extra*mu[j]
                mu[j] = 0
            if p**3 <= root:
                for j in range(p**3//2, size, p**3):
                    coeff[j] = 0

    total = 0
    for i in range(size):
        if coeff[i]:
            d = 2*i+1
            total += coeff[i] * ((limit//(d*d) + 3)//4)
    return total


def below(n):
    return solve(n-1, isqrt(n-1))


if __name__ == "__main__":
    print(below(10**16))
