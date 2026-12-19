from math import isqrt
import numpy as np

MOD = 1_000_000_007


def roots(n):
    limit = 16
    while True:
        prime = np.ones(limit+1, dtype=bool)
        prime[:2] = False
        for p in range(2, isqrt(limit)+1):
            if prime[p]:
                prime[p*p::p] = False
        a = np.flatnonzero(prime)[:n]
        b = (np.flatnonzero(~prime)[2:])[:n]
        if len(a) == len(b) == n:
            return (a-1)%9+1, (b-1)%9+1
        limit *= 2


def solve(n, mod=MOD):
    a, b = roots(n)
    # LCS of suffixes. Only the choice of next digit is kept for each cell.
    take_a = np.empty((n, n), dtype=bool)
    below = np.zeros(n+1, dtype=np.int32)
    for i in range(n-1, -1, -1):
        same = a[i] == b
        row = below.copy()
        row[:-1] = np.maximum(below[:-1], below[1:]+same)
        np.maximum.accumulate(row[::-1], out=row[::-1])
        take_a[i] = ((below[:-1] > row[1:]) |
                     ((below[:-1] == row[1:]) & (a[i] < b)))
        below = row

    value = i = j = 0
    while i < n or j < n:
        if i < n and j < n and a[i] == b[j]:
            digit = a[i]
            i += 1
            j += 1
        elif j == n or (i < n and take_a[i, j]):
            digit = a[i]
            i += 1
        else:
            digit = b[j]
            j += 1
        value = (10*value+int(digit)) % mod
    return value


if __name__ == "__main__":
    print(solve(10000))
