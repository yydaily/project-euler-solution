from functools import lru_cache
from math import factorial


@lru_cache(None)
def first(n, moves):
    if moves == 0:
        return tuple(range(1, n+1))
    cap = 1 << (n-2)
    best = None
    for r in range(n, 0, -1):
        left = moves - (0 if r == n else 1 << (r-1))
        if 0 <= left < cap:
            prev = first(n-1, left)
            candidate = tuple(x+(x >= r) for x in prev) + (r,)
            if best is None or candidate < best:
                best = candidate
    return best


def solve(k):
    while k % 2 == 0:
        k //= 2
    n = k.bit_length()+1
    perm = first(n, k)
    return 1 + sum(factorial(n-i-1)*sum(y < x for y in perm[i+1:])
                   for i, x in enumerate(perm))


if __name__ == "__main__":
    print(solve(12**12))
