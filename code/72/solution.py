from functools import cache


@cache
def count_fractions(limit):
    total = limit * (limit - 1) // 2
    # Subtract pairs with gcd >= 2, grouping equal quotients.
    first = 2
    while first <= limit:
        quotient = limit // first
        last = limit // quotient
        total -= (last - first + 1) * count_fractions(quotient)
        first = last + 1
    return total


if __name__ == "__main__":
    print(count_fractions(1_000_000))
