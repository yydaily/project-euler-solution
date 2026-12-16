from functools import cache


def floor_sum(n, divisor):
    """Sum floor(i / divisor) for i from 0 through n."""
    q, r = divmod(n, divisor)
    return divisor * q * (q - 1) // 2 + q * (r + 1)


@cache
def count_fractions(limit):
    total = floor_sum(limit - 1, 2) - floor_sum(limit, 3)
    # Subtract pairs with gcd >= 2, grouping equal quotients.
    first = 2
    while first <= limit:
        quotient = limit // first
        last = limit // quotient
        total -= (last - first + 1) * count_fractions(quotient)
        first = last + 1
    return total


if __name__ == "__main__":
    print(count_fractions(12_000))
