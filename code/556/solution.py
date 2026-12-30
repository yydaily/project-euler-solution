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
    # Each composite is built once with its least prime factor.
    coeff = np.full(limit+1, -128, dtype=np.int8)
    primes = np.empty(int(limit**0.5)+1, dtype=np.int32)
    count = 0
    coeff[1] = 1
    for i in range(2, limit+1):
        if coeff[i] == -128:
            coeff[i] = -1 if i == 2 else (-2 if i % 4 == 1 else 0)
            if i*i <= limit:
                primes[count] = i
                count += 1
        for k in range(count):
            p = primes[k]
            j = i*p
            if j > limit:
                break
            if i % p:
                coeff[j] = coeff[i]*coeff[p]
            else:
                t = i//p
                second = 0 if p == 2 else (1 if p % 4 == 1 else -1)
                coeff[j] = 0 if t % p == 0 else coeff[t]*second
                break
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
