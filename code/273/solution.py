from bisect import bisect_left
from fractions import Fraction
from math import isqrt


def products(factors):
    # Keep each first factor fixed. Later factors can use either conjugate.
    values = []
    for x, y in factors:
        for i in range(len(values)):
            a, b = values[i]
            values.append((a*x - b*y, a*y + b*x))
            values.append((a*x + b*y, b*x - a*y))
        values.append((x, y))
    return [(max(abs(a), abs(b)), min(abs(a), abs(b))) for a, b in values]


def solve(limit):
    pairs = []
    for p in range(5, limit, 4):
        if any(p % d == 0 for d in range(2, isqrt(p) + 1)):
            continue
        for x in range(1, isqrt(p) + 1):
            y = isqrt(p - x*x)
            if x*x + y*y == p:
                pairs.append((x, y))
                break

    left = products(pairs[::2])
    right = sorted((Fraction(y, x), x, y) for x, y in products(pairs[1::2]))
    slopes = []
    sx, sy = [0], [0]
    for slope, x, y in right:
        slopes.append(slope)
        sx.append(sx[-1] + x)
        sy.append(sy[-1] + y)

    total = sy[-1]
    for a, b in left:
        total += b
        # Sum |ay-bx| and min(ay+bx, ax-by) across all right products.
        i = bisect_left(slopes, Fraction(b, a))
        j = bisect_left(slopes, Fraction(a - b, a + b))
        total += 2*a*sy[-1]
        total += 2*(b*sx[i] - a*sy[i])
        total += (a - b)*(sx[-1] - sx[j]) - (a + b)*(sy[-1] - sy[j])
    return total


if __name__ == "__main__":
    print(solve(150))
