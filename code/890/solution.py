import numpy as np
from numba import njit

MOD = 10**9 + 7


@njit
def extract(bits):
    size = len(bits) + 1
    poly = np.zeros(size, np.int64)
    choose = np.zeros(size, np.int64)
    poly[0] = choose[0] = 1
    for s, bit in enumerate(bits, 1):
        for j in range(s, 0, -1):
            choose[j] = (choose[j] + choose[j-1]) % MOD
        nxt = np.zeros(size, np.int64)
        for j in range(s):
            k = 2*j + bit
            acc = 0
            for i in range(max(0, k-s), min(k+1, s)):
                acc += poly[i] * choose[k-i]
                if (i & 7) == 7:
                    acc %= MOD
            nxt[j] = acc % MOD
        poly = nxt
    return poly[0]


def solve(n):
    return extract(np.array([int(c) for c in bin(n)[:1:-1]], dtype=np.int64))


if __name__ == "__main__":
    print(solve(7**777))
