from math import isqrt


def solve(limit):
    if limit < 3:
        return 0
    # At most 19 factors for n < 10**6, each worth at most 9.
    best = bytearray([9, 1, 2, 3, 4, 5, 6, 7, 8]) * ((limit + 8) // 9)
    del best[limit:]
    best[0] = best[1] = 0
    for a in range(2, isqrt(limit - 1) + 1):
        score = best[a]
        if score > (a - 1) % 9 + 1:
            continue  # A better split rules out a as a single factor.
        for b in range(a, (limit - 1) // a + 1):
            product = a * b
            candidate = score + best[b]
            if candidate > best[product]:
                best[product] = candidate
    return sum(best)


if __name__ == "__main__":
    print(solve(1_000_000))
