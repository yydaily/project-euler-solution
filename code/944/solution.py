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

    root = int(np.sqrt(n))
    while (root+1)**2 <= n:
        root += 1
    while root*root > n:
        root -= 1

    # Consecutive exponents for the small indices.
    first = pow2(n-root, table)
    bit = first
    ans = 0
    for i in range(root, 1, -1):
        x = n//i % MOD
        triangle = x*(x+1)//2 % MOD
        ans = (ans + bit*triangle) % MOD
        bit = (bit+bit) % MOD

    # Combine the two contributions at each shared block boundary.
    top = n//(root+1)
    ans = (ans + first*(top*(top+1)//2 % MOD)) % MOD
    for q in range(1, top+1):
        ans = (ans - q*pow2(n-n//q, table)) % MOD
    return ans


@njit
def pow2(e, table):
    v = table[0, e & 65535] * table[1, (e >> 16) & 65535] % MOD
    return v * table[2, e >> 32] % MOD


if __name__ == "__main__":
    print(solve(100000000000000))
