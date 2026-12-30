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
        for y in range(d, r//d+1):
            single = y-d+1
            dw = single + ways[y]
            dl = 2*single + ways[y] + lengths[y]
            for i in range(y*d, min(r+1,(y+1)*d)):
                ways[i] += dw
                lengths[i] += dl
        for q in range(min(size-r,n//(d*d)),0,-1):
            i = size+1-q
            denom = q*d
            y = n//denom
            j = y if y <= r else size+1-denom
            single = y - d + 1
            ways[i] += single + ways[j]
            lengths[i] += 2 * single + ways[j] + lengths[j]
    return ((n % MOD) * (k % MOD) + ways[size] % MOD * ((k + 1) % MOD)
            - lengths[size]) % MOD


def solve(n):
    return count(n, n, isqrt(n))


if __name__ == "__main__":
    print(solve(10**10))
