from math import isqrt

import numpy as np

MOD = 10**8


def solve(n):
    # Handle k <= root directly and count the remaining quotients by layers.
    root = isqrt(n)
    total, q = 0, n
    for k in range(1, root + 1):
        following = n // (k + 1)
        total += q * (following + 1) + 2 * k * (q - root)
        q = following
    total -= q * (q + 1) // 2

    # Count ordered triples with product <= n by inclusion-exclusion.
    c = 1
    while (c + 1)**3 <= n:
        c += 1
    indices = np.arange(1, root + 1, dtype=np.int64)
    triples = c**3
    for i in range(1, c + 1):
        x = n // i
        r = isqrt(x)
        # Symmetry pairs (i,j) and (j,i) in the c by c square.
        pairs = x // i + 2 * int((x // indices[i:r]).sum())
        triples += 3 * (pairs - r*r)
    return (total - triples) % MOD


if __name__ == "__main__":
    print(solve(10**12))
