from math import gcd


def sum_hits(limit):
    rad = [1] * limit
    for p in range(2, limit):
        if rad[p] == 1:
            for n in range(p, limit, p):
                rad[n] *= p

    candidates = sorted((rad[x], x) for x in range(1, limit)
                        if 2 * rad[x] * (rad[x] + 1) < limit)
    total = 0
    for c in range(3, limit):
        bound = c // rad[c]
        if bound <= 2:
            continue
        for r, x in candidates:
            # Choose x by its smaller radical, not its numerical value.
            if r * (r + 1) >= bound:
                break
            if x >= c:
                continue
            s = rad[c - x]
            if r < s and r * s < bound and gcd(x, c) == 1:
                total += c
    return total


print(sum_hits(120_000))
