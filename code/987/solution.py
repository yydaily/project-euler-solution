from functools import lru_cache
from itertools import combinations_with_replacement
from math import factorial, prod

RANKS = [tuple((i+j) % 13 for j in range(5)) for i in range(10)]


def count(starts):
    k = len(starts)
    if any(starts[i+4] < starts[i]+5 for i in range(k-4)):
        return 0
    if starts.count(0) + starts.count(9) > 4:
        return 0
    load = [0]*13
    for i in starts:
        for r in RANKS[i]:
            load[r] += 1
    marked = [0]*13

    @lru_cache(None)
    def colours(mask, suits):
        if not mask:
            return 1
        if not suits:
            return 0
        j = mask.bit_length()-1
        rest = mask ^ (1 << j)
        ways = colours(rest, suits-1)
        for i in range(j):
            if rest >> i & 1 and 5 <= starts[j]-starts[i] <= 8:
                ways += colours(rest ^ (1 << i), suits-1)
        return suits*ways

    def avoid(j, mask):
        if j == k:
            ways = colours(mask, 4)
            if not ways:
                return 0
            for r in range(13):
                ways *= factorial(4-marked[r])//factorial(4-load[r])
            return ways
        all_ways = avoid(j+1, mask)
        for r in RANKS[starts[j]]:
            marked[r] += 1
        flush = avoid(j+1, mask | (1 << j))
        for r in RANKS[starts[j]]:
            marked[r] -= 1
        return all_ways - flush

    result = avoid(0, 0)
    colours.cache_clear()
    return result // prod(factorial(starts.count(i)) for i in set(starts))


def solve(k):
    return sum(count(s) for s in combinations_with_replacement(range(10), k))


if __name__ == "__main__":
    print(solve(8))
