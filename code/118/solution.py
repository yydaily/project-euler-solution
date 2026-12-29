from math import gcd, isqrt, prod

FULL = (1 << 9) - 1


def primes_up_to(limit):
    sieve = bytearray([1]) * (limit + 1)
    for p in range(2, isqrt(limit) + 1):
        if sieve[p]:
            for i in range(p * p, limit + 1, p):
                sieve[i] = 0
    return [p for p in range(2, limit + 1) if sieve[p]]


def prime_counts():
    # All nine digits sum to 45, so every possible prime has at most eight digits.
    primes = primes_up_to(10_000)
    small_primes = set(primes)
    # The product through 47 fits in 60 bits. Try it before the larger product.
    first = prod(p for p in primes if p <= 47)
    rest = prod(p for p in primes if p > 47)
    counts = [0] * (FULL + 1)

    def is_prime(n):
        if n <= 10_000:
            return n in small_primes
        return gcd(n, first) == 1 and gcd(n, rest) == 1

    def visit(value, used):
        if value and is_prime(value):
            counts[used] += 1
        if value >= 10**7:
            return
        available = FULL ^ used
        while available:
            bit = available & -available
            available ^= bit
            visit(value * 10 + bit.bit_length(), used | bit)

    visit(0, 0)
    return counts


def count_sets(counts):
    ways = [0] * (FULL + 1)
    ways[0] = 1
    for mask in range(1, FULL + 1):
        # Only one prime in the set contains the smallest remaining digit.
        first = mask & -mask
        part = mask
        while part:
            if part & first:
                ways[mask] += counts[part] * ways[mask ^ part]
            part = (part - 1) & mask
    return ways[FULL]


if __name__ == "__main__":
    print(count_sets(prime_counts()))
