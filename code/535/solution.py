from functools import lru_cache
from math import isqrt

MOD = 10**9


def roots(n):
    r = isqrt(n)
    return r*(n+1) - r*(r+1)*(2*r+1)//6


def copies(n):
    # Find the largest number of complete expanded blocks.
    lo, hi = 0, 1
    while hi < n and hi+weight(hi) <= n:
        lo, hi = hi, hi*2
    while hi-lo > 1:
        mid = (lo+hi)//2
        if mid+weight(mid) <= n:
            lo = mid
        else:
            hi = mid
    return lo


@lru_cache(None)
def weight(n):
    if n <= 1:
        return n
    k = copies(n)
    return roots(n-k) + weight(k)


def solve(n):
    total = 0
    while n:
        k = copies(n)
        total += (n-k)*(n-k+1)//2
        n = k
    return total % MOD


if __name__ == "__main__":
    print(f"{solve(10**18):09d}")
