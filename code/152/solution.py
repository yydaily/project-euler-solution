from collections import Counter
from math import lcm


def subset_sums(values):
    sums = [0]
    for value in values:
        sums += [s + value for s in sums]
    return sums


def candidates(limit):
    keep = set(range(2, limit + 1))
    for p in range(2, limit + 1):
        if any(p % d == 0 for d in range(2, p)):
            continue
        q = p
        while q * p <= limit:
            q *= p
        # Inspect only the highest remaining power of p, with at most 13 multiples.
        while q >= 6:
            group = sorted(d for d in keep if d % q == 0)
            residues = [pow(d // q, -2, p * p) for d in group]
            possible = 0
            for mask, value in enumerate(subset_sums(residues)):
                if value % (p * p) == 0:
                    possible |= mask
            for i, d in enumerate(group):
                if not (possible >> i & 1):
                    keep.remove(d)
            if possible:
                break
            q //= p
    return sorted(keep)


def solve(limit):
    numbers = candidates(limit)
    scale = lcm(*numbers) ** 2
    values = [scale // (d * d) for d in numbers]
    # Put two extra weights on the side that benefits from pruning.
    mid = min(len(values), (len(values) + 1) // 2 + 2)
    remaining = sum(values)
    needs = [scale // 2]
    for value in values[:mid]:
        remaining -= value
        needs = [r for s in needs for r in (s, s - value) if 0 <= r <= remaining]
    counts = Counter(needs)
    return sum(counts[s] for s in subset_sums(values[mid:]))


if __name__ == "__main__":
    print(solve(80))
