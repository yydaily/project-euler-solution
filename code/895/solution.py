import numpy as np
from numba import njit

MOD = 989898989


@njit
def triangle(n):
    return n * (n + 1) // 2 if n > 0 else 0


@njit
def solve(m):
    powers = np.ones(m + 1, np.int64)
    for i in range(1, m + 1):
        powers[i] = 2 * powers[i-1] % MOD
    total = triangle(m-1)
    for length in range(1, m):
        total = (total + powers[length] * triangle(m-length-1)) % MOD

    zero = np.zeros(m + 2, np.int64)
    one = np.zeros(m + 2, np.int64)
    zero[0] = one[0] = 1
    for s in range(1, m-1):
        carry = 1 - s % 2
        target = (s + 1 - 3*carry) // 2
        ways = one[target] if carry else zero[target]
        weight = 0
        for d in range(1, m-s):
            r = m - s - d - 1
            count = 2 * triangle(r+1-carry) + (r+1)**2 - triangle(r-d+carry)
            weight = (weight + powers[d-1] * count) % MOD
        total = (total + weight * ways) % MOD
        for i in range(s, -1, -1):
            a = zero[i]
            b = one[i-1] if i else 0
            zero[i] = (3*a + b) % MOD
            one[i] = (a + 3*b) % MOD
    return 6 * total % MOD


if __name__ == "__main__":
    print(solve(9898))
