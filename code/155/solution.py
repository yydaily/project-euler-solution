from math import gcd


def count(limit):
    # Each layer contains both orientations of values first made with n capacitors.
    layers = [[], [(1, 1)]]
    # Both components are at most Fibonacci(limit + 1).
    prev, bound = 0, 1
    for _ in range(limit):
        prev, bound = bound, prev + bound
    seen = [bytearray(q + 1) for q in range(bound + 1)]
    seen[1][1] = 1
    pairs = 1
    for n in range(2, limit + 1):
        layer = []
        for i in range(1, n // 2 + 1):
            for a, b in layers[i]:
                for c, d in layers[n - i]:
                    p, q = a * d + b * c, b * d
                    factor = gcd(p, q)
                    p, q = p // factor, q // factor
                    if p > q:
                        p, q = q, p
                    if seen[q][p]:
                        continue
                    seen[q][p] = 1
                    pairs += 1
                    if n < limit:
                        layer.extend(((p, q), (q, p)))
        layers.append(layer)
    # Only unit capacitance is its own reciprocal.
    return 2 * pairs - 1


if __name__ == "__main__":
    print(count(18))
