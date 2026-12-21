from itertools import combinations
from functools import lru_cache
from math import isqrt


def possible(vectors, d):
    points = vectors + [-v for v in vectors]
    bad = {x-y for x in points for y in points}

    @lru_cache(None)
    def valid(group):
        sums = [(group[0], 0)]
        for x in group[1:]:
            sums = [(s+x, p) for s,p in sums] + [(s-x, 1-p) for s,p in sums]
        blocked = 0
        for s, p in sums:
            if s == 0:
                return False
            if s in bad:
                if len(group) < d:
                    return False
                blocked |= 1 << p
        return blocked != 3

    def visit(chosen, start):
        if len(chosen) == d:
            return True
        for i in range(start, len(vectors)-d+len(chosen)+1):
            x = vectors[i]
            if all(valid(g+(x,)) for k in range(3, len(chosen)+1, 2)
                   for g in combinations(chosen, k)):
                if visit(chosen+(x,), i+1):
                    return True
        return False

    return visit((), 0)


def solve(n):
    d = (n-1).bit_length()+1
    for m in range(1, 10001):
        vectors = []
        for x in range(isqrt(m)+1):
            y = isqrt(m-x*x)
            if x*x+y*y == m:
                vectors.append(x*4096+y)
                if x and y:
                    vectors.append(x*4096-y)
        if len(vectors) >= d and possible(vectors,d):
            return m
    raise ValueError("search range exhausted")


if __name__ == "__main__":
    print(solve(500))
