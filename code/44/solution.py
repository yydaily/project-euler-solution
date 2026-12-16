from itertools import count
from math import isqrt


def pentagonal(n):
    return n * (3 * n - 1) // 2


def is_pentagonal(value):
    discriminant = 24 * value + 1
    root = isqrt(discriminant)
    return root * root == discriminant and root % 6 == 5


def minimum_difference():
    # Search differences in increasing order, so the first match is minimal.
    for n in count(1):
        difference = pentagonal(n)
        # For gap = k - j, P(n) = P(k) - P(j) = P(gap) + 3 * gap * j.
        # Thus gap < n and gap = n (mod 3), since P(i) = i (mod 3).
        for gap in range(n - 3, 0, -3):
            j, remainder = divmod(difference - pentagonal(gap), 3 * gap)
            if remainder == 0 and is_pentagonal(2 * pentagonal(j) + difference):
                return difference


print(minimum_difference())
