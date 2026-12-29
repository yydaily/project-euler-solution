from math import isqrt


def product_sum(limit):
    if limit < 2:
        return 0
    # [2, k] plus k - 2 ones gives a valid product of 2k.
    best = [2 * k for k in range(limit + 1)]

    def extend(product, k, start):
        last = 1 + (limit - k) // (product - 1)
        for factor in range(start, last + 1):
            # k = product - sum + number of non-unit factors.
            next_k = k + (product - 1) * (factor - 1)
            value = product * factor
            best[next_k] = min(best[next_k], value)
            # Any further factor must be at least this one.
            if next_k + (value - 1) * (factor - 1) <= limit:
                extend(value, next_k, factor)

    for first in range(2, isqrt(limit - 1) + 2):
        extend(first, 1, first)
    return sum(set(best[2:]))


if __name__ == "__main__":
    print(product_sum(12_000))
