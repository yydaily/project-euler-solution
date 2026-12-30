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
    primes = []
    work = np.zeros(k+1, np.int32)
    work[1] = 1
    exponent = (n+1) % (MOD-1)
    total, choose = 0, 1
    t = 0
    for j in range(k):
        value = int(work[j])
        if j >= 2:
            # Future slots contain powers, earlier slots contain inverses.
            if value == 0:
                value = power(j, exponent)
                if j*j < k:
                    primes.append((j, value))
            for p, w in primes:
                if p*j >= k:
                    break
                work[p*j] = w*value % MOD
                if j % p == 0:
                    break
            work[j] = MOD-(MOD//j)*work[MOD % j] % MOD
        if j > 0:
            choose = choose*(k+2-j) % MOD*work[j] % MOD
        words = 1
        if j == 1:
            words = (n+1) % MOD
        elif j >= 2:
            words = (value-1)*work[j-1] % MOD
        sign = 1 if (k-j) % 2 == 0 else -1
        t = (t+int(j == 0)+sign*choose)*500000004 % MOD
        weight = 1-t
        total += weight*words % MOD
    return total % MOD


if __name__ == "__main__":
    print(solve(10**7, 10**12))
