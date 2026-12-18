from math import isqrt

import numpy as np

MOD = 10**8


def solve(n):
    # Adjacent quotient products and the ordinary divisor summatory function.
    total = 0
    k = 1
    while k <= n:
        q = n // k
        end = n // q
        total += q * ((end - k) * q + n // (end + 1) + end - k + 1)
        k = end + 1

    # Count ordered triples with product <= n by inclusion-exclusion.
    c = 1
    while (c + 1)**3 <= n:
        c += 1
    indices = np.arange(1, isqrt(n) + 1, dtype=np.int64)
    triples = c**3
    for i in range(1, c + 1):
        x = n // i
        r = isqrt(x)
        terms = x // indices[:r]
        triples += 3 * (int(terms.sum()) + int(terms[c:].sum()) - r*r)
    return (total - triples) % MOD


if __name__ == "__main__":
    print(solve(10**12))
