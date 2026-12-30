from math import isqrt
import numpy as np
from numba import njit


@njit
def solve(limit, root):
    bound = int(root**0.5)
    composite = np.zeros(bound+1, dtype=np.bool_)
    for p in range(3, bound+1, 2):
        if not composite[p]:
            composite[p*p::2*p] = True

    block = 1 << 16
    size = (root+1)//2
    mu = np.empty(block, np.int8)
    coeff = np.empty(block, np.int8)
    product = np.empty(block, np.int32)
    total = 0
    for lo in range(0, size, block):
        length = min(block, size-lo)
        mu.fill(1)
        coeff.fill(1)
        product.fill(1)
        # A local index j represents the odd number 2*(lo+j)+1.
        for p in range(3, bound+1, 2):
            if composite[p]:
                continue
            extra = 1 if p % 4 == 3 else 0
            for j in range((p//2-lo) % p, length, p):
                product[j] *= p
                coeff[j] = -coeff[j] + extra*mu[j]
                mu[j] = -mu[j]
            square = p*p
            for j in range((square//2-lo) % square, length, square):
                product[j] *= p
                coeff[j] = extra*mu[j]
                mu[j] = 0
            cube = square*p
            if cube <= root:
                for j in range((cube//2-lo) % cube, length, cube):
                    coeff[j] = 0

        for j in range(length):
            d = 2*(lo+j)+1
            value = coeff[j]
            # Unless both coefficients vanished, at most one prime is missing.
            if product[j] != d:
                value = -value + (mu[j] if (d//product[j]) % 4 == 3 else 0)
            if value:
                total += value * ((limit//(d*d) + 3)//4)
    return total


def below(n):
    return solve(n-1, isqrt(n-1))


if __name__ == "__main__":
    print(below(10**16))
