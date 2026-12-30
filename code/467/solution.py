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
    # Bit k represents column n-1-k. Store the horizontal differences of LCS.
    same, greater = [0]*10, [0]*10
    for k, digit in enumerate(reversed(b)):
        same[digit] |= 1 << k
    for d in range(8, 0, -1):
        greater[d] = greater[d+1] | same[d+1]

    row = 0
    take_a = [0]*n
    for i in range(n-1, -1, -1):
        match = same[a[i]]
        diff = row - (match & ~row)
        row = (row | match) & diff
        take_a[i] = row | (greater[a[i]] & ~diff)

    value = i = j = 0
    while i < n or j < n:
        if i < n and j < n and a[i] == b[j]:
            digit = a[i]
            i += 1
            j += 1
        elif j == n or (i < n and (take_a[i] >> (n-1-j)) & 1):
            digit = a[i]
            i += 1
        else:
            digit = b[j]
            j += 1
        value = (10*value+int(digit)) % mod
    return value


if __name__ == "__main__":
    print(solve(10000))
