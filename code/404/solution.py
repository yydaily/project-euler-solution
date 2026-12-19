"""Enumerate primitive directions in vectorized rows. Requires NumPy."""
from math import isqrt

import numpy as np


def count(limit):
    cap = isqrt(limit)
    total = 0
    for m in range(1, isqrt(cap) + 1):
        n = np.arange(1 + m % 2, isqrt(cap - m*m) + 1, 2, dtype=np.int64)
        u = m*m - n*n
        v = 2*m*n
        a = abs(2*u - v)
        b = abs(u + 2*v)
        keep = (np.maximum(a, b) < 2 * np.minimum(a, b)) & (a*b <= 2*limit)
        # Only 5 can be common to the components of a primitive rotation.
        keep &= (a % 5 != 0)
        n = n[keep]
        base = (a[keep] * b[keep] // 2)[np.gcd(m, n) == 1]
        total += int((limit // base).sum())
    return total


if __name__ == "__main__":
    print(count(10**17))
