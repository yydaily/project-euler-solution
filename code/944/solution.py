import numpy as np
from numba import njit

MOD = 1234567891


@njit
def solve(n):
    # Exponents below 2^48 use three base-65536 digits.
    table = np.empty((3, 65536), dtype=np.int64)
    step = 2
    for i in range(3):
        v = 1
        for j in range(65536):
            table[i, j] = v
            v = v * step % MOD
        step = v

    ans, left = 0, 2
    before = pow2(n-1, table)
    while left <= n:
        q = n // left
        right = n // q
        after = pow2(n-right, table)
        x = q % MOD
        triangle = x*(x+1)//2 % MOD
        ans = (ans + (before-after)*triangle) % MOD
        before = after
        left = right+1
    return ans


@njit
def pow2(e, table):
    v = table[0, e & 65535] * table[1, (e >> 16) & 65535] % MOD
    return v * table[2, e >> 32] % MOD


if __name__ == "__main__":
    print(solve(100000000000000))
