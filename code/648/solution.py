import numpy as np
from numba import njit

MOD = 10**9


@njit
def coefficients(n):
    power = np.zeros(n+1, np.int64)
    power[0], power[1] = 1, MOD-1
    term = power.copy()
    total = term.copy()
    skip = np.zeros(n+1, np.int64)
    for i in range(1, n+1):
        # B_i - B_(i-1) = rho*(1-rho)^(2*i-1).
        for j in range(1, n+1):
            skip[j] = (skip[j]+power[j-1]) % MOD
        for j in range(n, i-1, -1):
            value = 0
            for k in range(1, min(j-i+1, 2*i)+1):
                value += term[j-k]*skip[k]
                if k % 8 == 0:
                    value %= MOD
            term[j] = value % MOD
            total[j] = (total[j]+term[j]) % MOD
        term[i-1] = 0
        for _ in range(2):
            for j in range(n, 0, -1):
                power[j] = (power[j]-power[j-1]) % MOD
    return total


if __name__ == "__main__":
    print(coefficients(1000).sum() % MOD)
