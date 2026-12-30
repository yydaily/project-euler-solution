from math import gcd, isqrt, lcm


def solve(order):
    scale = lcm(*range(1, order + 1))
    fractions = [
        (a, b, a * (scale // b))
        for b in range(2, order + 1)
        for a in range(1, b) if gcd(a, b) == 1
    ]
    sums = set()

    def add(xy_sum, num, den):
        if num >= den:
            return
        g = gcd(num, den)
        if den // g <= order:
            sums.add(xy_sum + (num // g) * (scale // (den // g)))

    for i, (p, q, x) in enumerate(fractions):
        for u, v, y in fractions[i:]:
            # With common denominator d, the two numerators are a and b.
            a, b, d = p * v, u * q, q * v
            xy_sum = x + y
            # Exponents 1, -1, 2, -2 respectively.
            add(xy_sum, a + b, d)
            add(xy_sum, a * b, d * (a + b))
            square = a * a + b * b
            root = isqrt(square)
            if root * root == square:
                add(xy_sum, root, d)
                add(xy_sum, a * b, d * root)
    total = sum(sums)
    return (total + scale) // gcd(total, scale)


if __name__ == "__main__":
    print(solve(35))
