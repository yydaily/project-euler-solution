from fractions import Fraction
from math import gcd


def feasible(u, v):
    # The B/A spoiled counts are in ratios 5u/(59v), 41u/(90v) and u/v.
    g = gcd(5 * u, 59 * v)
    a, b = 59 * v // g, 5 * u // g
    if b > 640:
        return False
    g = gcd(41 * u, 90 * v)
    c, d = 90 * v // g, 41 * u // g
    if d > 3776:
        return False

    # Combine the three products with ratio u/v into one multiplier z.
    max_z = 1888 // u + 3776 // u + 5664 // u
    first = 6 * v * a - 5 * u * b
    fourth = 6 * v * c - 5 * u * d
    unit = 5 * u * u - 6 * v * v
    for x in range(1, 640 // b + 1):
        for y in range(1, 3776 // d + 1):
            z, remainder = divmod(first * x + fourth * y, unit)
            if remainder == 0 and 3 <= z <= max_z:
                return True
    return False


def solve():
    best_u, best_v = 59, 41  # m = 1
    for u in range(1, 1889):
        # Only factors of 5 and 41 can still cancel against v.
        b0, d0 = 5 * u // gcd(u, 59), 41 * u // gcd(u, 90)
        if b0 > 5 * 640:
            continue
        step = (5 if b0 > 640 else 1) * (41 if d0 > 3776 else 1)
        for v in range(step, (u * best_v - 1) // best_u + 1, step):
            if gcd(u, v) == 1 and feasible(u, v):
                best_u, best_v = u, v
                break
    return Fraction(41 * best_u, 59 * best_v)


if __name__ == "__main__":
    print(solve())
