from itertools import zip_longest
from math import isqrt

LIMIT = 2_000_000_000
STEP = 840
PRIMES = [p for p in range(2, isqrt(LIMIT + 9) + 1)
          if all(p % q for q in range(2, isqrt(p) + 1))]


def prime(n):
    for p in PRIMES:
        if p*p > n:
            break
        if n % p == 0:
            return False
    return n > 1


def practical(n):
    sigma = 1
    for p in PRIMES:
        if p*p > n:
            break
        if n % p:
            continue
        if p > sigma + 1:
            return False
        factor = 1
        while n % p == 0:
            n //= p
            factor = factor*p + 1
        sigma *= factor
    return n <= sigma + 1


def candidates(start):
    # Sieve the indices j for which start + 840*j + offset is composite.
    size = (LIMIT - start) // STEP + 1
    keep = bytearray([1]) * size
    for p in PRIMES:
        if p <= 7:
            continue
        inverse = pow(STEP, -1, p)
        for delta in (-9, -3, 3, 9):
            first = -(start + delta) * inverse % p
            if start + delta + first * STEP == p:
                first += p
            keep[first::p] = bytes(len(range(first, size, p)))
    return keep


def paradises():
    left, right = candidates(20), candidates(820)
    for i, flags in enumerate(zip_longest(left, right, fillvalue=0)):
        for start, ok in zip((20, 820), flags):
            if not ok:
                continue
            n = i * STEP + start
            if any(prime(n+j) for j in (-7, -5, -1, 1, 5, 7)):
                continue
            if all(practical(n+j) for j in (-8, -4, 0, 4, 8)):
                yield n


if __name__ == "__main__":
    values = paradises()
    print(sum(next(values) for _ in range(4)))
