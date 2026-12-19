from functools import lru_cache


@lru_cache(None)
def count(bound, budget, carry, first):
    if budget < 0:
        return 0
    if bound == 0:
        return int(not first)
    total = 0
    # The first digit must be nonzero after removing trailing base-five zeros.
    for d in range(int(first), min(4, bound) + 1):
        out = (2*d + carry) // 5
        total += count((bound-d)//5, budget-out, out, False)
    return total


def solve(n):
    total, zeros = 0, 0
    while n >= 5:
        n //= 5
        zeros += 1
        total += count(n, zeros-1, 0, True)
    return total


if __name__ == "__main__":
    print(solve(10**18))
