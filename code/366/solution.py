from bisect import bisect_right
from functools import lru_cache

MOD = 10**8
FIB = [1, 2]
while FIB[-1] <= 10**18:
    FIB.append(FIB[-1] + FIB[-2])


@lru_cache(None)
def prefix(n):
    if n < 3:
        return 0
    f = FIB[bisect_right(FIB, n) - 1]
    t, h = n - f, (f - 1) // 2
    # M(f+i) = i for 2*i < f, otherwise M(i).
    m = min(t, h)
    total = prefix(f - 1) + m * (m + 1) // 2
    if t > h:
        total += prefix(t) - prefix(h)
    return total % MOD


if __name__ == "__main__":
    print(prefix(10**18))
