from functools import cache
from math import isqrt


@cache
def primitive_weight(m):
    # Include both signs of b. Remove pairs with gcd d > 1.
    total = 0
    for b in range(1, isqrt(m) + 1):
        a = isqrt(m - b * b)
        total += a * (a + 1)
    for d in range(2, isqrt(m // 2) + 1):
        total -= d * primitive_weight(m // (d * d))
    return total


def divisor_sum(m):
    # Sum d over all positive pairs (d, k) with d*k <= m.
    root = isqrt(m)
    total = 0
    for i in range(1, root + 1):
        q = m // i
        total += i * q + (q * (q + 1) - root * (root + 1)) // 2
    return total


def solve(n):
    total = divisor_sum(n)  # Positive real divisors.
    left = 2
    previous = 0
    while left <= n:
        q = n // left
        right = n // q
        current = primitive_weight(right)
        total += (current - previous) * divisor_sum(q)
        previous = current
        left = right + 1
    return total


if __name__ == "__main__":
    print(solve(10**8))
