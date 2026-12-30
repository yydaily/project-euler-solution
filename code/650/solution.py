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
        value, decay = p*scale % MOD, 1
        jump = power(p, p-1)
        step = jump*p % MOD
        for m in range(p, limit+1, p):
            x = m
            while x % p == 0:
                value = value*jump % MOD
                decay = decay*inv % MOD
                x //= p
            # No other multiple of p occurs before m+p.
            for n in range(m, min(m+p, limit+1)):
                sums[n] = sums[n]*(value+MOD-scale) % MOD
                value = value*decay % MOD
            jump = jump*step % MOD
    return (sums.sum()-1) % MOD


if __name__ == "__main__":
    print(solve(20000))
