import numpy as np
from numba import njit

MOD = 10**9 + 7


@njit
def coefficient(n, k):
    inverse = np.empty(k+1, dtype=np.int64)
    inverse[1] = 1
    choose, total = 1, 0
    for j in range(k):
        base, exp, power = k-j, n, 1
        while exp:
            if exp & 1:
                power = power*base % MOD
            base = base*base % MOD
            exp >>= 1
        total = (total + choose*power) % MOD
        i = j+1
        if i > 1:
            inverse[i] = MOD - (MOD//i)*inverse[MOD%i] % MOD
        choose = (MOD-choose)*(n+1-j) % MOD * inverse[i] % MOD
    return total


if __name__ == "__main__":
    print(coefficient(10**7, 4*10**6))
