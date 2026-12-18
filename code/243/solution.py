def solve():
    # Nine distinct primes are necessary, and replacing 23 by 29 already fails.
    base = phi = 1
    for p in (2, 3, 5, 7, 11, 13, 17, 19, 23):
        base *= p
        phi *= p - 1

    # For d = base * m with no new primes, m * gap must exceed 15499.
    gap = 15499 * base - 94744 * phi
    multiplier = 15499 // gap + 1
    return base * multiplier


if __name__ == "__main__":
    print(solve())
