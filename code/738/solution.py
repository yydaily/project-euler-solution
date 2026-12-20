from math import isqrt

import numpy as np
from numba import njit

MOD = 1_000_000_007


@njit
def count(n, k, r):
    size = r + n // (r + 1)
    ways = np.zeros(size + 1, dtype=np.int64)
    lengths = np.zeros(size + 1, dtype=np.int64)
    for d in range(r, 1, -1):
        first = d*d if d*d <= r else size + 1 - n // (d*d)
        for i in range(first, size + 1):
            x = i if i <= r else n // (size + 1 - i)
            y = x // d
            j = y if y <= r else size + 1 - n // y
            single = y - d + 1
            ways[i] += single + ways[j]
            lengths[i] += 2 * single + ways[j] + lengths[j]
    return ((n % MOD) * (k % MOD) + ways[size] % MOD * ((k + 1) % MOD)
            - lengths[size]) % MOD


def solve(n):
    return count(n, n, isqrt(n))


if __name__ == "__main__":
    print(solve(10**10))
