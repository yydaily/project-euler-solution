import numpy as np
from numba import njit

MOD = 1_000_000_007


@njit
def scaled_total(n):
    composite = np.zeros(n, np.bool_)
    p = 2
    while p*p < n:
        if not composite[p]:
            composite[p*p::p] = True
        p += 1

    # Scale each divisor probability by 12 to keep pair weights integral.
    choices = np.zeros(10, np.int64)
    weight = np.zeros((10, 10), np.int64)
    for a in range(1, 10):
        for u in range(1, a+1):
            choices[a] += int(a % u == 0)
    for a in range(1, 10):
        for b in range(1, 10):
            for u in range(2, a+1):
                for v in range(1, u):
                    if a % u == 0 and b % v == 0:
                        weight[a, b] += 144//(choices[a]*choices[b])

    right = np.zeros(10, np.int64)
    ways = 1
    scaled = 0
    for p in range(n-1, 1, -1):
        if composite[p]:
            continue
        x = p
        while x:
            d = x % 10
            x //= 10
            if d:
                for b in range(1, 10):
                    scaled += weight[d, b]*right[b]
                right[d] += 1
                ways = ways*choices[d] % MOD
    return (scaled % MOD)*ways % MOD


def solve(n):
    return scaled_total(n)*pow(144, -1, MOD) % MOD


if __name__ == "__main__":
    print(solve(10**8))
