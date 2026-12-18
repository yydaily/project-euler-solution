def no_carry(limit, n, base):
    # Count x < limit with no carry in n + x, from low to high digits.
    count, ways = 0, 1
    while limit:
        limit, digit = divmod(limit, base)
        n, required = divmod(n, base)
        choices = base - required
        count = min(digit, choices) * ways + (count if digit < choices else 0)
        ways *= choices
    return count


def residues(n, base, digits):
    values, place = [0], 1
    for _ in range(digits):
        n, digit = divmod(n, base)
        values = [v + d * place for d in range(base - digit) for v in values]
        place *= base
    return values


def compatible(a, b):
    while b:
        if a % 5 + b % 5 >= 5:
            return False
        a //= 5
        b //= 5
    return True


def solve(digits, n):
    limit = 10**digits - n
    two, five = 2**digits, 5**digits
    binary = residues(n, 2, digits)
    inv = pow(five, -1, two)
    both = 0
    for a in residues(n, 5, digits):
        for b in binary:
            # Unique x in [0, 10^digits) with residues a and b.
            t = (b - a) * inv % two
            x = a + five * t
            if x < limit and x & n == 0 and compatible(t, n // five):
                both += 1
    return limit - no_carry(limit, n, 2) - no_carry(limit, n, 5) + both


if __name__ == "__main__":
    print(solve(18, 10**12 - 10))
