from math import isqrt

import numpy as np


def solve(n):
    prime = np.ones(n + 1, dtype=bool)
    prime[:2] = False
    for p in range(2, isqrt(n) + 1):
        if prime[p]:
            prime[p*p::p] = False

    # Local counts for a pair of angles, one angle, and two equal angles.
    pairs, single, equal = np.ones((3, n + 1), dtype=np.int32)
    for p in 4 * np.flatnonzero(prime[1::4]) + 1:
        p = int(p)
        pairs[p::p] *= 7
        single[p::p] *= 3
        power, e = p*p, 2
        while power <= n:
            section = slice(power, None, power)
            pairs[section] //= 3*e*(e-1) + 1
            pairs[section] *= 3*e*(e+1) + 1
            single[section] //= 2*e - 1
            single[section] *= 2*e + 1
            if e % 2 == 0:
                equal[section] //= e - 1
                equal[section] *= e + 1
            power *= p
            e += 1

    triangles = (2*pairs - 3*single + 3*equal - 2) // 6
    return int(np.dot(triangles.astype(np.int64), np.arange(n+1)))


if __name__ == "__main__":
    print(solve(10**7))
