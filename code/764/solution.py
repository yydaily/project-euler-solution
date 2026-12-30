from math import gcd

import numpy as np
from numba import njit

MOD = 10**9


@njit
def solve(n):
    limit = 0
    while (limit + 1)**4 <= 2*n:
        limit += 1
    mu = np.zeros(limit + 2, dtype=np.int64)
    mu[1] = 1
    odd = np.zeros(limit + 1, dtype=np.int64)
    all_b = np.zeros(limit + 1, dtype=np.int64)
    total = 0
    for d in range(1, limit + 1, 2):
        if mu[d] == 0:
            continue
        for j in range(3*d, limit + 1, 2*d):
            mu[j] -= mu[d]

        # Prefix sums on all multiples and on odd multiples of d.
        hi = limit // d
        last = (hi + 1) // 2
        for i in range(1, hi + 1):
            v = (i*d)**4
            all_b[i] = all_b[i-1] + v % MOD
            if i % 2:
                odd[(i+1)//2] = odd[i//2] + ((v-1)//8) % MOD

        split = 0
        for a in range(d, limit + 1, 2*d):
            u = a**4
            lo = (a//d + 1) // 2
            while last > lo and u + ((2*last-1)*d)**4 > 2*n:
                last -= 1
            if last > lo:
                part = (last-lo)*(3*((u-1)//8 % MOD) + 1 + a*d*(last+lo))
                part += 5*(odd[last]-odd[lo])
                total += mu[d]*part

            while hi and 4*(u + 4*(hi*d)**4) > n:
                hi -= 1
            if hi:
                while split < hi and 4*((split+1)*d)**4 < u:
                    split += 1
                k = min(split, hi)
                part = (3*hi+2*k)*(u % MOD) + 20*all_b[hi] - 8*all_b[k]
                part += 2*a*d*hi*(hi+1)
                total += mu[d]*part
            total %= MOD
            if hi == 0 and last <= lo:
                break
    return total % MOD


if __name__ == "__main__":
    print(f"{solve(10**16):09d}")
