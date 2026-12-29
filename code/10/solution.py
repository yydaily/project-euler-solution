from itertools import compress
from math import isqrt


def sum_primes_below(limit):
    if limit <= 2:
        return 0

    # Index i represents the odd number 2*i + 1.
    size = limit // 2
    is_prime = bytearray(b"\x01") * size
    is_prime[0] = 0  # 1 is not prime.
    for p in range(3, isqrt(limit - 1) + 1, 2):
        if not is_prime[p // 2]:
            continue
        # Odd multiples are 2*p apart, or p positions in the sieve.
        start = p * p // 2
        is_prime[start::p] = bytes(len(range(start, size, p)))

    return 2 + sum(compress(range(1, limit, 2), is_prime))


if __name__ == "__main__":
    print(sum_primes_below(2000000))
