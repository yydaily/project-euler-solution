from itertools import combinations
from math import isqrt


def smallest_prime():
    # A six-digit family exists, so covering all numbers up to six digits suffices.
    limit = 1_000_000
    composite = bytearray(limit)
    for p in range(2, isqrt(limit - 1) + 1):
        if not composite[p]:
            composite[p * p :: p] = b"\x01" * len(range(p * p, limit, p))

    # Changing the units leaves at most four primes. Changing 1, 2, 4 or 5
    # positions gives at least three multiples of 3, so change exactly three.
    for p in range(1001, limit, 2):
        if composite[p]:
            continue
        digits = str(p)
        for digit in "012":  # The smallest member needs seven larger replacements.
            positions = [i for i, d in enumerate(digits[:-1]) if d == digit]
            for places in combinations(positions, 3):
                step = sum(10 ** (len(digits) - 1 - i) for i in places)
                base = p - int(digit) * step
                start = 1 if places[0] == 0 else 0  # No leading zero.
                if sum(not composite[base + d * step] for d in range(start, 10)) == 8:
                    return p


if __name__ == "__main__":
    print(smallest_prime())
