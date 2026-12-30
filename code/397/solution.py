"""Count triangles in batches of primitive factor pairs. Requires NumPy."""
from math import isqrt

import numpy as np


def halves(a, n, rounding=-1):
    # Sum floor(a*t/2) or ceil(a*t/2) for t=1..n.
    return (a * (n * (n + 1) // 2) + rounding * (a % 2) * ((n + 1) // 2)) // 2


def endpoints(k, u, v, x, end):
    p, q = k - u, v - k
    width = 2 * np.maximum(0, q) - p
    count = np.minimum(end, (2*x - 1) // width)
    total = 2 * (x * count - halves(width, count)).sum()

    # For each right angle, integrality first restricts t to multiples of step.
    for side, weight in ((p, 1), (q, 2)):
        valid = side < 0
        d = -side[valid]
        square = k[valid]**2
        g = np.gcd(d, square)
        step = d // g
        bound = (width[valid] - q[valid]) * step + square // g
        hits = np.minimum(end[valid] // step, 2*x // bound)
        total -= weight * (hits // (1 + bound % 2)).sum()
    return int(total)


def middle(k, u, v, x, end):
    # Reversing u and v gives the same middle-angle count.
    a, b = k + np.minimum(u, v), k + np.maximum(u, v)
    last = np.minimum(end, 2*x // (a+b))
    first = np.minimum(last, (2*x+2) // (a+2*b))
    second = np.minimum(last, (2*x+2) // (2*a+b))
    total = halves(a, first, 1) + halves(b, first, 1) - first
    total += x * (second-first) - halves(b, second) + halves(b, first)
    total += (2*x+1) * (last-second) - (a+b) * ((last-second) * (last+second+1) // 2)
    return int(total.sum())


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
            total += endpoints(k, u, v, x, counts)
            total += endpoints(k, v, u, x, counts)
            total += 2 * middle(k, u, v, x, counts)
    return total


if __name__ == "__main__":
    print(solve(10**6, 10**9))
