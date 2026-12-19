import numpy as np
from numba import njit

MOD = 10**9 + 7


@njit
def solve(n):
    inner = np.zeros(n+1, np.int64)
    for depth in range((n-1)//5, -1, -1):
        row = np.zeros(n+1, np.int64)
        row[1] = depth
        for size in range(4, n-5*depth+1):
            ways = inner[size-5] if size >= 6 else 0
            # Unordered lengths first; swap the two children if unequal.
            s = size-2
            for left in range(1, s//2+1):
                term = row[left]*row[s-left]
                ways += term if left*2 == s else 2*term
                if left % 4 == 0:
                    ways %= MOD
            row[size] = ways % MOD
        inner = row
    return inner.sum() % MOD


if __name__ == "__main__":
    print(solve(2000))
