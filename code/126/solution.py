from math import isqrt


def layer_counts(limit):
    count = [0] * (limit + 1)
    for a in range(1, isqrt(limit // 6) + 1):
        max_b = isqrt(a * a + limit // 2) - a
        for b in range(a, max_b + 1):
            max_c = (limit // 2 - a * b) // (a + b)
            for c in range(b, max_c + 1):
                size = 2 * (a * b + (a + b) * c)
                # The difference between consecutive layers grows by eight.
                delta = 4 * (a + b + c)
                while size <= limit:
                    count[size] += 1
                    size += delta
                    delta += 8
    return count


print(layer_counts(20_000).index(1000))
