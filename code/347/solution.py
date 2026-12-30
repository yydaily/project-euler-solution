from array import array
from bisect import bisect_right
from itertools import accumulate
from math import isqrt


def solve(limit):
    bound = limit // 2
    prime = bytearray(b"\x01") * (bound + 1)
    for p in range(2, isqrt(bound) + 1):
        if prime[p]:
            prime[p*p::p] = bytes((bound - p*p) // p + 1)
    # Store the prime table and its larger prefix sums in fixed-width arrays.
    primes = array("I", (i for i in range(2, bound + 1) if prime[i]))
    del prime
    prefix = array("Q", accumulate(primes, initial=0))

    total = 0
    for i, p in enumerate(primes):
        if p * p > limit:
            break
        # For q > limit / p^2 only p*q fits.
        end = bisect_right(primes, limit // p)
        split = bisect_right(primes, limit // (p*p), lo=i + 1)
        total += p * (prefix[end] - prefix[split])
        for j in range(i + 1, split):
            q = primes[j]
            x = p * q
            while x * q <= limit:
                x *= q
            best = x
            while x % q == 0:
                best = max(best, x)
                x *= p
                if x > limit:
                    x //= q
            total += best
    return total


if __name__ == "__main__":
    print(solve(10000000))
