from fractions import Fraction
from math import isqrt


def solve(order):
    fractions = sorted({Fraction(a, b) for b in range(2, order + 1) for a in range(1, b)})
    sums = set()
    for i, x in enumerate(fractions):
        for y in fractions[i:]:
            # Write x = a / d and y = b / d with a common denominator.
            a = x.numerator * y.denominator
            b = y.numerator * x.denominator
            d = x.denominator * y.denominator
            roots = [a + b]
            square = a * a + b * b
            root = isqrt(square)
            if root * root == square:
                roots.append(root)
            for r in roots:
                # Positive and negative exponents give reciprocal constructions.
                for z in (Fraction(r, d), Fraction(a * b, d * r)):
                    if z < 1 and z.denominator <= order:
                        sums.add(x + y + z)
    result = sum(sums, Fraction())
    return result.numerator + result.denominator


if __name__ == "__main__":
    print(solve(35))
