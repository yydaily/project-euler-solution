import numpy as np
from numba import njit

MOD = 10**9+7


@njit
def power(a, e):
    r = 1
    while e:
        if e & 1:
            r = r*a % MOD
        a = a*a % MOD
        e //= 2
    return r


@njit
def solve(k, n):
    inv = np.zeros(k+1, np.int32)
    inv[1] = 1
    exponent = (n+1) % (MOD-1)
    total, choose = 0, 1
    t = 0
    for j in range(k):
        if j >= 2:
            inv[j] = MOD-(MOD//j)*inv[MOD % j] % MOD
        if j > 0:
            choose = choose*(k+2-j) % MOD*inv[j] % MOD
        words = 1
        if j == 1:
            words = (n+1) % MOD
        elif j >= 2:
            words = (power(j, exponent)-1)*inv[j-1] % MOD
        sign = 1 if (k-j) % 2 == 0 else -1
        t = (t+int(j == 0)+sign*choose)*500000004 % MOD
        weight = 1-t
        total += weight*words % MOD
    return total % MOD


if __name__ == "__main__":
    print(solve(10**7, 10**12))
