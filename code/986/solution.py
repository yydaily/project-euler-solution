from math import gcd
import numpy as np
from numba import njit


@njit
def dies(c, d, k):
    s = c+d
    a = np.zeros(s, dtype=np.int32)
    a[-1] = k
    while True:
        for _ in range(8):
            for i in range(d):
                a[i] = (a[i]+a[i+c]) >> 1
            for i in range(d, s):
                a[i] = (a[i]+a[i-d]) >> 1
        if a.max() == 0:
            return True
        if a.min() > 0:
            return False


@njit
def threshold(c, d):
    low, high = 0, 1
    while dies(c, d, high):
        low, high = high, 2*high
    while high-low > 1:
        mid = (low+high)//2
        if dies(c, d, mid):
            low = mid
        else:
            high = mid
    return low


def solve(limit):
    # The C++ version certifies both boundary values for every reduced pair.
    table = [0] + [threshold(1, i) for i in range(1, (3*limit+1)//2+1)]
    total = 0
    for c in range(1, limit+1):
        for d in range(1, limit+1):
            if gcd(c, d) != 1:
                continue
            k = threshold(c, 1) if d == 1 else table[d+(c-1)//2]
            total += (2*k+1)*(limit//max(c, d))
    return total


if __name__ == "__main__":
    print(solve(160))
