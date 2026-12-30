from math import gcd, isqrt

import numpy as np
from numba import njit


def directions(k, bound):
    vectors = []
    for x in range(1, k + 1):
        if x*(x+1)//2 > bound:
            break
        count = 0
        for y in range(1, k + 1):
            count += sum(gcd(j, y) == 1 for j in range(1, x + 1))
            if count > k:
                break
            if gcd(x, y) == 1:
                vectors.append((x, y))
    return np.array(sorted(vectors, key=lambda v: v[1] / v[0]), dtype=np.int64)


@njit
def minimum(vectors, k, axis, bound, upper):
    dp = np.full((k + 1, bound + 1), upper, dtype=np.int32)
    dp[0, 0] = axis
    # min_width[j] uses the processed prefix. min_height[r] uses the suffix.
    min_width = np.full(k + 1, bound + 1, dtype=np.int64)
    min_width[0] = 0
    min_height = np.zeros(k + 1, dtype=np.int64)
    freq = np.zeros(k + 2, dtype=np.int64)
    for x, y in vectors:
        freq[y] += 1
    for seen, (x, y) in enumerate(vectors, 1):
        freq[y] -= 1
        available = 0
        for height in range(1, len(freq)):
            for _ in range(min(freq[height], k-available)):
                available += 1
                min_height[available] = min_height[available-1] + height
            if available == k:
                break

        for j in range(min(k, seen), max(0, k-available-1), -1):
            low = min_width[j-1] + x
            min_width[j] = min(min_width[j], low)
            r = k-j
            high = bound-r
            if r:
                high = min(high, (upper//(2*min_height[r])-r)//2)
            for width in range(low, high + 1):
                cost = dp[j-1, width-x] + 2*((2*width-x+axis)*y + axis*x)
                if cost < dp[j, width]:
                    dp[j, width] = cost
    return dp[k].min()


def solve(n):
    m = n // 4
    upper = sum(2*(2*i-1)*i for i in range(1, m+1))
    bound = isqrt(upper // 2)
    vectors = directions(m, bound)
    return min(minimum(vectors, m-a, a, bound, upper) for a in (0, 1))


if __name__ == "__main__":
    print(solve(1000))
