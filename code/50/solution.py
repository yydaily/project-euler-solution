from bisect import bisect_left
from itertools import accumulate
from math import isqrt


def longest_prime_sum(limit):
    if limit <= 2:
        return 0

    composite = bytearray(limit)
    for p in range(2, isqrt(limit - 1) + 1):
        if not composite[p]:
            composite[p * p :: p] = b"\x01" * len(range(p * p, limit, p))

    # The first k primes give the smallest possible sum of length k.
    primes = (p for p in range(2, limit) if not composite[p])
    prefix = list(accumulate(primes, initial=0))
    max_length = bisect_left(prefix, limit) - 1

    for length in range(max_length, 0, -1):
        for end in range(length, len(prefix)):
            total = prefix[end] - prefix[end - length]
            if total >= limit:
                break  # Moving a fixed-length window right only increases its sum.
            if not composite[total]:
                return total


if __name__ == "__main__":
    print(longest_prime_sum(1_000_000))
