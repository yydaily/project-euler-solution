import numpy as np
from numba import njit

MOD = 10**9+7


@njit
def power(a, e):
    result = 1
    while e:
        if e & 1:
            result = result*a % MOD
        a = a*a % MOD
        e //= 2
    return result


@njit
def solve(limit):
    composite = np.zeros(limit+1, np.bool_)
    sums = np.ones(limit+1, np.int64)
    for p in range(2, limit+1):
        if composite[p]:
            continue
        for j in range(p*p, limit+1, p):
            composite[j] = True
        inv = power(p, MOD-2)
        scale = power(p-1, MOD-2)
        value, decay = p, 1
        for n in range(p, limit+1):
            value = value*decay % MOD
            if n % p == 0:
                x, jump = n, power(p, n-1)
                while x % p == 0:
                    value = value*jump % MOD
                    decay = decay*inv % MOD
                    x //= p
            sums[n] = sums[n]*(value-1) % MOD*scale % MOD
    return (sums.sum()-1) % MOD


if __name__ == "__main__":
    print(solve(20000))
