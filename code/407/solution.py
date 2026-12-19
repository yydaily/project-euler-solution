"""Group complementary idempotents by their smaller factor. Requires NumPy."""
from math import gcd, isqrt

import numpy as np


def solve(limit):
    best = np.ones(limit + 1, dtype=np.int32)
    for d in range(2, isqrt(limit) + 1):
        end = limit // d
        # Inverses depend only on m modulo d. Zero marks a non-unit.
        inv = np.zeros(d, dtype=np.int32)
        for r in range(1, min(d, end - d + 1)):
            if gcd(r, d) == 1:
                inv[r] = pow(r, -1, d)
        for start in range(d + 1, end + 1, 250_000):
            stop = min(start + 250_000, end + 1)
            m = np.arange(start, stop, dtype=np.int32)
            x = m * inv[m % d]
            candidate = np.where(x == 0, 1, np.maximum(x, d*m + 1 - x))
            current = best[d*start:d*stop:d]
            np.maximum(current, candidate, out=current)
    return int(best[2:].sum(dtype=np.int64))


if __name__ == "__main__":
    print(solve(10**7))
