from itertools import combinations, product
from math import isqrt


def smallest_prime():
    limit = 1_000_000
    # Every candidate ends in 1, 3, 7 or 9. Store only odd numbers.
    composite = bytearray(limit // 2)
    for p in range(3, isqrt(limit - 1) + 1, 2):
        if not composite[p // 2]:
            start = p * p // 2
            composite[start::p] = b"\x01" * len(range(start, len(composite), p))

    # Up to six digits, exactly three non-unit places must change.
    for length in range(4, 7):
        places = [10**i for i in range(1, length)]
        best = limit
        for stars in combinations(places, 3):
            step = sum(stars)
            fixed = [p for p in places if p not in stars]
            start = 1 if places[-1] in stars else 0
            for digits in product(range(10), repeat=len(fixed)):
                if start == 0 and digits[-1] == 0:
                    continue  # A fixed leading digit cannot be zero.
                part = sum(d * p for d, p in zip(digits, fixed))
                for unit in (1, 3, 7, 9):
                    base = part + unit
                    if base % 3 == 0 or base + start * step >= best:
                        continue
                    primes = [base + d * step for d in range(start, 10)
                              if not composite[(base + d * step) // 2]]
                    if len(primes) == 8:
                        best = min(best, primes[0])
        if best < limit:
            return best


if __name__ == "__main__":
    print(smallest_prime())
