import numpy as np
from numba import njit


@njit
def lattice(x):
    # Positive pairs in the disk by symmetry, plus the positive real axis.
    r = int((x//2)**0.5)
    total = 0
    for a in range(1, r+1):
        total += int((x-a*a)**0.5)
    return 2*total-r*r+int(x**0.5)


@njit
def solve(n):
    limit = int(n**0.5)
    coeff = np.ones(limit+1, dtype=np.int16)
    composite = np.zeros(limit+1, dtype=np.bool_)
    for p in range(2, limit+1):
        if composite[p]:
            continue
        first = -1 if p == 2 else (-2 if p % 4 == 1 else 0)
        second = 0 if p == 2 else (1 if p % 4 == 1 else -1)
        for j in range(p, limit+1, p):
            composite[j] = True
            t = j//p
            if t % p:
                coeff[j] *= first
            elif t//p % p:
                coeff[j] *= second
            else:
                coeff[j] = 0
    total = last = points = 0
    for d in range(1, limit+1):
        if coeff[d]:
            x = n//(d*d)
            if x != last:
                last, points = x, lattice(x)
            total += coeff[d]*points
    return total


if __name__ == "__main__":
    print(solve(10**14))
