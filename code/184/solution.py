from math import gcd, isqrt


def count(radius):
    limit = radius * radius - 1
    # The vertical line contributes radius - 1 points on each ray.
    singles, pairs, triples = radius - 1, 0, 0
    for x in range(1, radius):
        for y in range(1 - radius, radius):
            norm = x * x + y * y
            if norm > limit or gcd(x, y) != 1:
                continue
            weight = isqrt(limit // norm)
            triples += weight * pairs
            pairs += weight * singles
            singles += weight
    # Exactly two choices of ray signs surround the origin.
    return 2 * triples


if __name__ == "__main__":
    print(count(105))
