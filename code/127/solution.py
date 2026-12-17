from math import gcd


def sum_hits(limit):
    rad = [1] * limit
    for p in range(2, limit):
        if rad[p] == 1:
            for n in range(p, limit, p):
                rad[n] *= p

    candidates = sorted((rad[a], a) for a in range(1, limit // 2))
    total = 0
    for c in range(3, limit):
        bound = c // rad[c]
        if bound <= 2:
            continue
        for ra, a in candidates:
            # b > a >= 1, so rad(b) is at least 2.
            if 2 * ra >= bound:
                break
            if 2 * a < c and ra * rad[c - a] < bound and gcd(a, c) == 1:
                total += c
    return total


print(sum_hits(120_000))
