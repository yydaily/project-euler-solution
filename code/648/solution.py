import numpy as np
from numba import njit

MOD = 10**9


@njit
def extra(i, p):
    # At most eight factors may contribute coefficients divisible by p.
    power, free, cost = 1, 8, 0
    while power <= i//p:
        power *= p
    while power > 1:
        count = i//power
        omit = min(count, free)
        degree = power if p == 2 else 4*(power//5)
        cost += (count-omit)*degree
        free -= omit
        power //= p
    return cost


@njit
def coefficients(n):
    power = np.zeros(n+1, np.int64)
    power[0], power[1] = 1, MOD-1
    term = power.copy()
    total = term.copy()
    skip = np.zeros(n+1, np.int64)
    previous = 0
    for i in range(1, n+1):
        start = i+min(extra(i, 2), extra(i, 5))
        if start > n:
            break
        # B_i - B_(i-1) = rho*(1-rho)^(2*i-1).
        for j in range(1, n+1):
            skip[j] = (skip[j]+power[j-1]) % MOD
        for j in range(n, start-1, -1):
            value = 0
            for k in range(1, min(j-previous, 2*i)+1):
                value += term[j-k]*skip[k]
                if k % 8 == 0:
                    value %= MOD
            term[j] = value % MOD
            total[j] = (total[j]+term[j]) % MOD
        previous = start
        for _ in range(2):
            for j in range(n, 0, -1):
                power[j] = (power[j]-power[j-1]) % MOD
    return total


if __name__ == "__main__":
    print(coefficients(1000).sum() % MOD)
