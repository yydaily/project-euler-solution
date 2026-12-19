"""Count triangles in batches of primitive factor pairs. Requires NumPy."""
from math import isqrt

import numpy as np


def contribution(k, u, v, x):
    # A = 45 degrees, plus its reflection at C.
    p, q = k - u, v - k
    lo = np.maximum(-x, q - x)
    hi = (p - 1) // 2
    total = 2 * np.maximum(0, hi - lo + 1).sum()

    # B = 45 degrees.
    low = np.maximum(1 - (k + u + 1) // 2, k + v - x)
    high = np.minimum((k + v - 1) // 2, x - k - u)
    total += np.maximum(0, high - low + 1).sum()

    # A second 45-degree angle implies a right angle at B or C.
    for side, weight in ((p, 1), (q, 2)):
        valid = side < 0
        r, rem = np.divmod(k[valid] ** 2, -side[valid])
        twice = p[valid] + q[valid] - r
        hit = (rem == 0) & (twice % 2 == 0)
        hit &= (2 * lo[valid] <= twice) & (twice <= 2 * hi[valid])
        total -= weight * np.count_nonzero(hit)
    return int(total)


def solve(limit, x):
    total = 0
    cap = 2 * x + limit
    for small in range(1, isqrt(limit) + 1):
        for a_first in (True, False):
            if a_first and small % 2 == 0:
                continue
            large = np.arange(small + int(not a_first),
                              min(limit // small, isqrt(cap)) + 1)
            large = large[np.gcd(large, small) == 1]
            if not a_first:
                large = large[large % 2 == 1]
            a, b = (small, large) if a_first else (large, small)
            k, u, v = a * b, a * a, 2 * b * b
            counts = np.minimum(limit // k, cap // np.maximum(u, v))
            # Expand only a bounded batch of scale factors at a time.
            ends = counts.cumsum()
            if not ends.size:
                continue
            for start in range(0, ends[-1], 100_000):
                pos = np.arange(start, min(start + 100_000, ends[-1]))
                i = np.searchsorted(ends, pos, side="right")
                t = ends[i] - pos
                h = t * k[i]
                left = t * (u if a_first else u[i])
                right = t * (v[i] if a_first else v)
                total += contribution(h, left, right, x)
                total += contribution(h, right, left, x)
    return total


if __name__ == "__main__":
    print(solve(10**6, 10**9))
