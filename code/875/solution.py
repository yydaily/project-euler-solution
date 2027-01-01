import numpy as np
from numba import njit

MOD = 1001961001
INV4, INV30, INV24 = 751470751, 968562301, 960212626


@njit
def cubes(t):
    u = t * (t + 1) % MOD
    return u * u % MOD * INV4 % MOD


@njit
def fourths(t):
    u = t * (t + 1) % MOD
    return u * (2*t + 1) % MOD * (3*u - 1) % MOD * INV30 % MOD


@njit
def sevenths(t):
    u = t * (t + 1) % MOD
    square = u * u % MOD
    return square * ((3*square - 4*u + 2) % MOD) % MOD * INV24 % MOD


@njit
def solve(n):
    split = 1
    while split**3 < n:
        split += 1
    bound = n // split
    prefix = np.arange(bound + 1, dtype=np.int64)
    for p in range(2, bound + 1):
        if prefix[p] == p:
            for d in range(p, bound + 1, p):
                prefix[d] -= prefix[d] // p
    for d in range(1, bound + 1):
        weight = 1 if d % 2 else (16 if d % 4 == 0 else 0)
        term = prefix[d] * d % MOD * d % MOD * d % MOD
        prefix[d] = (prefix[d-1] + weight * term) % MOD

    # large[k] stores the same prefix at floor(n/k).
    large = np.empty(split, dtype=np.int64)
    for k in range(split-1, 0, -1):
        x = n // k
        value = (fourths(x) - 8*fourths(x//2)) % MOD
        y, coeff = x//4, 31*64
        while y:
            value = (value + coeff*fourths(y)) % MOD
            y //= 2
            coeff = coeff * 8 % MOD
        left, prev = 2, 1
        while left <= x:
            q = x // left
            right = x // q
            power = cubes(right)
            subtotal = prefix[q] if q <= bound else large[k*left]
            value = (value - (power-prev)*subtotal) % MOD
            left, prev = right+1, power
        large[k] = value

    total = prev = 0
    left = 1
    while left <= n:
        q = n // left
        right = n // q
        power = sevenths(right)
        subtotal = prefix[q] if q <= bound else large[left]
        total = (total + (power-prev)*subtotal) % MOD
        left, prev = right+1, power
    return total


if __name__ == "__main__":
    print(solve(12345678))
