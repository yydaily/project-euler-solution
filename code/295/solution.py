from collections import Counter
from itertools import combinations
from math import gcd, isqrt


def solve(limit):
    # All chords of squared length d yield nested sets of radii.
    lower = {}
    for a in range(1, isqrt(8 * limit) + 1, 2):
        for b in range(1, a + 1, 2):
            if gcd(a, b) != 1:
                continue
            d = a * a + b * b
            z = b * pow(a, -1, d) % d
            first = (z * (d - z) - 1) // d | 1
            if d * (first * first + 1) <= 4 * limit * limit:
                lower[d] = min(first, lower.get(d, first))

    # Keep only radii shared by multiple chord lengths for inclusion-exclusion.
    shared = {}
    total = 0
    lengths = sorted(lower)
    for d in lengths:
        last = isqrt(4 * limit * limit // d - 1)
        size = (last - lower[d]) // 2 + 1
        total += size * (size + 1) // 2

    # Equal radii belong to the same interval. Keep only its first occurrences.
    for start in range(0, limit, 2048):
        bound = 4 * min(limit, start + 2048)**2
        seen = {}
        for d in lengths:
            first = lower[d]
            if d * (first * first + 1) > bound:
                continue
            last = isqrt(bound // d - 1)
            for k in range(first, last + 1, 2):
                square = d * (k * k + 1) // 4
                if square in seen:
                    shared.setdefault(square, [seen[square]]).append(d)
                else:
                    seen[square] = d
            lower[d] = (last + 1) | 1  # First odd parameter not yet visited.

    intersections = Counter()
    for group in shared.values():
        for size in range(2, len(group) + 1):
            intersections.update(combinations(group, size))
    for subset, size in intersections.items():
        pairs = size * (size + 1) // 2
        total += pairs if len(subset) % 2 else -pairs
    return total


if __name__ == "__main__":
    print(solve(100000))
