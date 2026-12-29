from itertools import combinations
from math import isqrt


def sieve(limit):
    composite = bytearray(limit + 1)
    for p in range(2, isqrt(limit) + 1):
        if not composite[p]:
            composite[p * p :: p] = b"\x01" * len(range(p * p, limit + 1, p))
    return [p for p in range(2, limit + 1) if not composite[p]]


def minimum_sum(size, bound):
    # Every member is below bound. Cover the square root of every concatenation.
    primes = sieve(isqrt(bound * 10 ** len(str(bound - 1))))
    candidates = [p for p in primes if p < bound and p not in (2, 5)]
    scale = {p: 10 ** len(str(p)) for p in candidates}
    best = bound

    def passes(a, b, exact=False):
        if (a + b) % 3 == 0:
            return False
        ab = a * scale[b] + b
        ba = b * scale[a] + a
        # Both have the same digit count, so each exceeds sqrt(max(ab, ba)).
        limit = isqrt(max(ab, ba))
        product = ab * ba
        for p in primes:
            if p > limit:
                break
            # Only reject composites here. Verify full sets by trial division.
            if not exact and p > 47:
                return pow(2, ab - 1, ab) == 1 and pow(2, ba - 1, ba) == 1
            if product % p == 0:
                return False
        return True

    selected = []

    def search(options, need, total):
        nonlocal best
        if len(options) < need:
            return
        if need == 1:
            for p in options:
                if total + p >= best:
                    break
                pairs = combinations(selected + [p], 2)
                if all(passes(a, b, exact=True) for a, b in pairs):
                    best = total + p
                    break
            return

        for i, p in enumerate(options):
            if len(options) - i < need or total + need * p >= best:
                break
            # Any later q needs room for p and another need - 2 primes above p.
            cutoff = best - total - (need - 1) * p
            remaining = []
            for q in options[i + 1:]:
                if q >= cutoff:
                    break
                if passes(p, q):
                    remaining.append(q)
            selected.append(p)
            search(remaining, need - 1, total + p)
            selected.pop()

    search(candidates, size, 0)
    if best == bound:
        raise ValueError("No set found below the sum bound")
    return best


if __name__ == "__main__":
    print(minimum_sum(5, 30_000))
