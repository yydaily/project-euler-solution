from math import isqrt


def product_sum(limit):
    # [2, k] plus k - 2 ones gives a valid product of 2k.
    best = [2 * k for k in range(limit + 1)]

    def extend(product, k, start):
        for factor in range(start, 2 * limit // product + 1):
            # k = product - sum + number of non-unit factors.
            next_k = k + (product - 1) * (factor - 1)
            if next_k > limit:
                break
            value = product * factor
            best[next_k] = min(best[next_k], value)
            extend(value, next_k, factor)

    for first in range(2, isqrt(2 * limit) + 1):
        extend(first, 1, first)
    return sum(set(best[2:]))


if __name__ == "__main__":
    print(product_sum(12_000))
