from math import gcd, isqrt


def counts(limit):
    by_longest = [0] * (limit + 1)
    # The hypotenuse is at most sqrt(5) * limit, hence m^2 < 3 * limit.
    for m in range(2, isqrt(3 * limit) + 1):
        for n in range(1 + m % 2, m, 2):
            if gcd(m, n) != 1:
                continue
            x, y = m * m - n * n, 2 * m * n
            for longest, pair_sum in ((x, y), (y, x)):
                if pair_sum > 2 * longest:
                    continue
                for scale in range(1, limit // longest + 1):
                    c, s = longest * scale, pair_sum * scale
                    # a + b = s and 1 <= a <= b <= c.
                    by_longest[c] += s // 2 - max(1, s - c) + 1
    return by_longest


def first_over(target):
    limit = 1
    while True:
        total = 0
        for c, count in enumerate(counts(limit)):
            total += count
            if total > target:
                return c
        limit *= 2


if __name__ == "__main__":
    print(first_over(1_000_000))
