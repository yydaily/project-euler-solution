from math import gcd
from numba import njit
import numpy as np


@njit
def solve(n):
    if n < 2:
        return 0
    # Index i represents 2*i+1.
    composite = np.zeros(n//2, dtype=np.bool_)
    composite[0] = True
    d = 3
    while d*d < n:
        if not composite[d//2]:
            composite[d*d//2::d] = True
        d += 2

    total = 0
    # The only odd k uses u = 1 and even v.
    v = 2
    while 3*v*v <= n:
        b, c = 3*v-1, 3*v*v-1
        if not composite[b//2] and not composite[c//2]:
            total += 2+b+c
        v += 2

    candidates = np.empty(int(np.sqrt(n))+1, dtype=np.int64)
    for k in range(2, n//4+1, 2):
        count, v = 0, 1
        while k*v*v <= n:
            c = k*v*v-1
            if not composite[c//2]:
                # Earlier candidates already have a prime first term.
                for j in range(count):
                    u = candidates[j]
                    b = k*u*v-1
                    if not composite[b//2] and gcd(u, v) == 1:
                        total += k*u*u-1+b+c
                candidates[count] = v
                count += 1
            v += 1
    return total


if __name__ == "__main__":
    print(solve(10**8))
