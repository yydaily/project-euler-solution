from itertools import count
from math import isqrt


def pentagonal(n):
    return n * (3 * n - 1) // 2


def is_pentagonal(value):
    discriminant = 24 * value + 1
    root = isqrt(discriminant)
    return root * root == discriminant and root % 6 == 5


def divisors(value):
    result = []
    for d in range(1, isqrt(value) + 1):
        if value % d == 0:
            result.append(d)
            if d * d != value:
                result.append(value // d)
    return result


def minimum_difference():
    # The first successful difference is minimal.
    for n in count(1):
        difference = pentagonal(n)
        # 2P(n) = n(3n-1) = gap * (6j + 3gap - 1).
        # The two factors n and 3n-1 are coprime.
        right = divisors(3 * n - 1)
        for a in divisors(n):
            for b in right:
                gap = a * b
                if gap >= n:
                    continue
                six_j = 2 * difference // gap - 3 * gap + 1
                if six_j % 6 == 0 and is_pentagonal(2 * pentagonal(six_j // 6) + difference):
                    return difference


print(minimum_difference())
