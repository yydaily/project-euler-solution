from itertools import permutations
from math import isqrt


def is_prime(n):
    if n < 2 or n % 2 == 0:
        return n == 2
    return all(n % d != 0 for d in range(3, isqrt(n) + 1, 2))


def largest_pandigital_prime():
    # For 2 <= k <= 9, only k = 7 and 4 have digit sums not divisible by 3.
    # Descending permutations give the largest prime first.
    for digits in ("7654321", "4321"):
        for perm in permutations(digits):
            candidate = int("".join(perm))
            if is_prime(candidate):
                return candidate


print(largest_pandigital_prime())
