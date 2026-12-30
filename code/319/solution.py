from functools import lru_cache
from math import isqrt

MOD = 10**9


def count(limit):
    # Invert the divisor sum directly for small exponents.
    cutoff = min(limit, 500000)
    prefix = [0] * (cutoff + 1)
    two = three = 1
    for i in range(1, cutoff + 1):
        two = 2 * two % MOD
        three = 3 * three % MOD
        new = (prefix[i] + three - two) % MOD
        for multiple in range(2 * i, cutoff + 1, i):
            prefix[multiple] -= new
        prefix[i] = (prefix[i - 1] + new) % MOD

    @lru_cache(None)
    def total(n):
        if n <= cutoff:
            return prefix[n]
        # Sum of 3^i - 2^i for 1 <= i <= n. Divide before reducing mod MOD.
        result = (pow(3, n + 1, 2 * MOD) + 1) // 2 - pow(2, n + 1, MOD)
        root = isqrt(n)
        # For k > root, count multiples of d by floor(n/d) - root.
        result -= n - root  # d = 1, U(1) = 1.
        previous = 1
        for d in range(2, root + 1):
            q = n // d
            current = prefix[d] if d <= cutoff else total(d)
            result -= prefix[q] if q <= cutoff else total(q)
            result -= (q - root) * (current - previous)
            previous = current
        return result % MOD

    return total(limit)


if __name__ == "__main__":
    print(count(10**10))
