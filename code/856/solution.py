from functools import lru_cache


@lru_cache(None)
def expected(counts, last):
    left = sum(r*counts[r-1] for r in range(1, 5))
    if not left:
        return 0
    value = 1
    for r in range(1, 5):
        ways = r*(counts[r-1] - (last == r))
        if not ways:
            continue
        nxt = list(counts)
        nxt[r-1] -= 1
        if r > 1:
            nxt[r-2] += 1
        value += ways*expected(tuple(nxt), r-1)/left
    return value


def solve():
    return f"{expected((0, 0, 0, 13), 0):.8f}"


if __name__ == "__main__":
    print(solve())
