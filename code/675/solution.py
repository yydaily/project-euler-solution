import numpy as np
from numba import njit

MOD = 1_000_000_087


@njit
def fraction(n):
    num = np.ones(n+1, np.int32)
    den = np.ones(n+1, np.int32)
    seen = np.zeros(n+1, np.bool_)
    for p in range(2, n+1):
        if seen[p]:
            continue
        factor = 1
        for i in range(p, n+1, p):
            seen[i] = True
            den[i] = den[i]*factor % MOD
            j = i
            while j % p == 0:
                factor += 2
                j //= p
            num[i] = num[i]*factor % MOD

    product = denominator = 1
    total = 0
    for i in range(2, n+1):
        product = product*num[i] % MOD
        denominator = denominator*den[i] % MOD
        total = (total*den[i]+product) % MOD
    return total, denominator


def solve(n):
    total, denominator = fraction(n)
    return total*pow(denominator, -1, MOD) % MOD


if __name__ == "__main__":
    print(solve(10**7))
