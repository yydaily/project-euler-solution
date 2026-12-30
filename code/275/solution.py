from collections import defaultdict
from functools import lru_cache

WIDTH = 9
# Pack one count per moment. Even choosing 18 arbitrary cells out of 162
# gives fewer than 2**96 possibilities.
BITS = 96
MASK = (1 << BITS) - 1


def runs(mask):
    groups = []
    while mask:
        low = mask & -mask
        block = mask & (mask ^ (mask + low))
        groups.append(block)
        mask ^= block
    return groups


LINES = [(m, runs(m), bin(m).count('1'), sum(i for i in range(WIDTH) if m >> i & 1))
         for m in range(1, 1 << WIDTH)]


@lru_cache(None)
def transitions(old):
    options = []
    for mask, groups, cost, weight in LINES:
        if any(not mask & c for c in old):
            continue  # A component would be cut off forever.
        for c in old:
            if len(groups) == 1:
                break
            merged = 0
            separate = []
            for g in groups:
                if g & c:
                    merged |= g
                else:
                    separate.append(g)
            groups = separate + [merged]
        # Each remaining component needs a contact in the next line.
        minimum = cost + (len(groups) if len(groups) > 1 else 0)
        if len(groups) > 1:
            # Every gap outside all component spans must eventually be bridged.
            covered = 0
            for c in groups:
                covered |= (1 << c.bit_length()) - (c & -c)
            span = covered.bit_length() - (covered & -covered).bit_length() + 1
            minimum += span - bin(covered).count('1')
        options.append((minimum, tuple(sorted(groups)), mask, cost, weight))
    return sorted(options)


def rows(n, symmetric):
    # Scan from the top. Fix horizontal translation by touching column zero.
    dp = [defaultdict(int) for _ in range(n + 1)]
    dp[0][(), False] = 1
    total = 0
    for used in range(n):
        for (old, hit), ways in dp[used].items():
            for minimum, groups, mask, cost, weight in transitions(old):
                if used + minimum > n:
                    break
                size = used + (2*cost - (mask & 1) if symmetric else cost)
                touched = hit or mask & 1
                counts = ways if symmetric else ways << (BITS * weight)
                if size < n:
                    dp[size][groups, touched] += counts
                elif size == n and len(groups) == 1 and touched:
                    if symmetric:
                        if mask & 1:
                            total += ways
                    else:
                        while mask:
                            x = (mask & -mask).bit_length() - 1
                            total += (counts >> (BITS * n * x)) & MASK
                            mask &= mask - 1
        dp[used].clear()
    return total


def columns(n):
    # Wide sculptures have height <= 9. Mark one occupied bottom cell as support.
    dp = {((), 0, 0, False): 1}
    total = 0
    for x in range(n):
        extra = max(0, WIDTH - x)
        following = defaultdict(int)
        for (old, used, moment, marked), ways in dp.items():
            for minimum, groups, mask, cost, _ in transitions(old):
                if used + minimum > n:
                    break
                size = used + cost
                if size + extra > n:
                    continue
                s = moment + x*cost
                if size == n:
                    if len(groups) == 1 and (s == 0 if marked else mask & 1 and s == n*x):
                        total += ways
                    continue
                # Future columns are contiguous, with at least one cell in each.
                r = n - size
                lower = s + r*(x + 1) + extra*(extra - 1)//2
                upper = s + r*x + r*(r + 1)//2
                if (marked and lower <= 0 <= upper) or (not marked and upper >= n*(x + 1)):
                    following[groups, size, s, marked] += ways
                if not marked and mask & 1 and lower <= n*x <= upper:
                    following[groups, size, s - n*x, True] += ways
        dp = following
    return total


def solve(n):
    return (rows(n, False) + columns(n) + rows(n, True)) // 2


if __name__ == "__main__":
    print(solve(18))
