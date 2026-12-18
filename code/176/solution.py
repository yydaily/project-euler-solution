def solve():
    # Each factor 2e + 1 of the divisor count determines one exponent.
    remaining = 2 * 47547 + 1
    exponents = []
    factor = 3
    while factor <= remaining:
        while remaining % factor == 0:
            exponents.append((factor - 1) // 2)
            remaining //= factor
        factor += 2

    # For an even leg, the square being factored is (leg / 2)^2.
    leg = 2
    for prime, power in zip((2, 3, 5, 7, 11), reversed(exponents)):
        leg *= prime**power
    return leg


if __name__ == "__main__":
    print(solve())
