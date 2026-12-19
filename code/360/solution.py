from math import isqrt

import numpy as np


def solve(k):
    r = 5**k
    # reps[t] counts x > 0, y >= 0 with x^2 + y^2 = t.
    squares = np.arange(isqrt(2 * r) + 1)**2
    reps = np.zeros(2 * r + 1, dtype=np.int16)
    for x2 in squares[1:]:
        reps[x2 + squares[:isqrt(2 * r - x2) + 1]] += 1

    total = r
    for left in range(1, r, 250000):
        z = np.arange(left, min(left + 250000, r))
        ways = reps[r - z].astype(np.int64) * reps[r + z]
        # Both factors have the same 5-adic valuation as z.
        power = 5
        for e in range(1, k):
            idx = np.arange(-left % power, len(z), power)
            idx = idx[z[idx] % (5 * power) != 0]
            ways[idx] = ways[idx] // (e + 1)**2 * (2 * e + 1)
            power *= 5
        total += 4 * int(z @ ways)
    return 6 * 2**k * total


if __name__ == "__main__":
    print(solve(10))
