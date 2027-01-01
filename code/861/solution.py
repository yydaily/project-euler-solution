from math import isqrt
import numpy as np
from numba import njit


@njit
def tables(n, r):
    small = np.arange(r+1, dtype=np.int64)-1
    large = np.zeros(r+1, dtype=np.int64)
    primes = []
    for i in range(1, r+1):
        large[i] = n//i-1
    for p in range(2, r+1):
        if small[p] == small[p-1]:
            continue
        prev = small[p-1]
        primes.append(p)
        end = min(r, n//(p*p))
        mid = min(end, r//p)
        for i in range(1, mid+1):
            large[i] -= large[i*p]-prev
        q = n//p
        for i in range(mid+1, end+1):
            large[i] -= small[q//i]-prev
        for v in range(r, p*p-1, -1):
            small[v] -= small[v//p]-prev
    return small, large, primes


@njit
def count(n, left, start, ways, low, high, small, large, primes):
    total = 0
    if low <= ways*2 <= high:
        pi = small[left] if left < len(small) else large[n//left]
        total = max(0, pi-start)
    if ways*4 > high and ways*2 < low:
        return total
    for i in range(start, len(primes)):
        p = primes[i]
        if p*p > left:
            break
        q, e = left//p, 1
        # For p^3 > left only p^2 and p times one larger prime remain.
        if q < p*p:
            if low <= ways*2 <= high:
                total += 1
            if low <= ways*4 <= high:
                pi = small[q] if q < len(small) else large[n//q]
                total += pi-i-1
            continue
        while q:
            w = ways*(e+e%2)
            if w > high:
                break
            if e > 1 and w >= low:
                total += 1
            if w*2 <= high and q > p:
                total += count(n, q, i+1, w, low, high, small, large, primes)
            e += 1
            q //= p
    return total


def solve(n, low=4, high=20):
    small, large, primes = tables(n, isqrt(n))
    return count(n, n, 0, 1, low, high, small, large,
                 np.asarray(primes, dtype=np.int64))


if __name__ == "__main__":
    print(solve(10**12))
