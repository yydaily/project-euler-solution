from math import isqrt


def layer_counts(limit):
    count = [0] * (limit + 1)
    for a in range(1, isqrt(limit // 6) + 1):
        max_b = isqrt(a * a + limit // 2) - a
        for b in range(a, max_b + 1):
            first, delta = 2 * b * (2 * a + b), 4 * (a + 2 * b)
            step = 2 * (a + b)
            while first <= limit:
                # With the layer fixed, increase c from b in unit steps.
                for size in range(first, limit + 1, step):
                    count[size] += 1
                first += delta
                delta += 8
                step += 4
    return count


print(layer_counts(20_000).index(1000))
