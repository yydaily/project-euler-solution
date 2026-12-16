from collections import defaultdict
from math import isqrt


def prime_permutation_sequence():
    limit = 10_000
    composite = bytearray(limit)
    for p in range(2, isqrt(limit - 1) + 1):
        if not composite[p]:
            for m in range(p * p, limit, p):
                composite[m] = 1

    groups = defaultdict(set)
    for c in range(1001, limit, 2):
        if composite[c]:
            continue

        group = groups["".join(sorted(str(c)))]
        # Both endpoints are odd. The midpoint must be an earlier prime in this group.
        for a in group:
            b = (a + c) // 2
            if b in group and (a, c) != (1487, 8147):
                return f"{a}{b}{c}"
        group.add(c)


if __name__ == "__main__":
    print(prime_permutation_sequence())
