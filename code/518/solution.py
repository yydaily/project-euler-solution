from math import gcd
from numba import njit
import numpy as np


@njit
def solve(n):
    # Index i represents 2*i+1.
    composite = np.zeros(n//2, dtype=np.bool_)
    composite[0] = True
    d = 3
    while d*d < n:
        composite[d*d//2::d] = True
        d += 2

    total = 0
    for k in range(2, n//4+1):
        if k % 2 and k != 3:
            continue
        u = 1
        while k*(u+1)**2 <= n:
            a = k*u*u-1
            if a == 2 or (k % 2 == 0 and not composite[a//2]):
                v = u+1
                while k*v*v <= n:
                    b, c = k*u*v-1, k*v*v-1
                    if not composite[b//2] and not composite[c//2] and gcd(u, v) == 1:
                        total += a+b+c
                    v += 2 if k == 3 else 1
            if k == 3:
                break
            u += 1
    return total


if __name__ == "__main__":
    print(solve(10**8))
