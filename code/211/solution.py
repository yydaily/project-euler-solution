from math import isqrt

import numpy as np


def solve(limit):
    bound = isqrt(limit - 1)
    sieve = np.ones(bound + 1, dtype=bool)
    sieve[:2] = False
    for p in range(2, isqrt(bound) + 1):
        if sieve[p]:
            sieve[p * p::p] = False
    primes = np.flatnonzero(sieve).tolist()

    total = 0
    block = 1 << 19
    for low in range(1, limit, block):
        high = min(low + block, limit)
        remaining = np.arange(low, high, dtype=np.int64)
        sigma = np.ones(high - low, dtype=np.int64)
        for p in primes:
            if p * p >= high:
                break
            power, factor = p, 1
            while power < high:
                indices = slice(-low % power, None, power)
                remaining[indices] //= p
                # Replace the factor for p^(a-1) by the factor for p^a.
                if factor > 1:
                    sigma[indices] //= factor
                factor += power * power
                sigma[indices] *= factor
                power *= p

        # A remaining prime can only occur to the first power.
        mask = remaining > 1
        sigma[mask] *= 1 + remaining[mask] ** 2
        roots = np.rint(np.sqrt(sigma)).astype(np.int64)
        hits = np.flatnonzero(roots * roots == sigma)
        total += int(hits.sum()) + low * len(hits)
    return total


if __name__ == "__main__":
    print(solve(64_000_000))
