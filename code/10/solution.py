from math import isqrt


def sum_primes_below(limit):
    if limit <= 2:
        return 0

    # Index i represents the odd number 2*i + 1.
    size = limit // 2
    composite = bytearray(size)
    for p in range(3, isqrt(limit - 1) + 1, 2):
        if composite[p // 2]:
            continue
        # Odd multiples are 2*p apart, or p positions in the sieve.
        start = p * p // 2
        composite[start::p] = b"\x01" * len(range(start, size, p))

    return 2 + sum(p for p in range(3, limit, 2) if not composite[p // 2])


if __name__ == "__main__":
    print(sum_primes_below(2000000))
