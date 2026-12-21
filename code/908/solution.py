import numpy as np
from numba import njit

MOD = 1111211113


@njit
def solve(n):
    bound = 160*n
    prime = np.zeros(bound + 1, np.int32)
    for p in range(2, bound + 1):
        if not prime[p]:
            for j in range(p, bound + 1, p):
                prime[j] = p
    mu = np.ones(n+1, np.int64)
    inv = np.ones(n+1, np.int64)
    for i in range(2, n+1):
        p = prime[i]
        mu[i] = 0 if i // p % p == 0 else -mu[i // p]
        inv[i] = MOD - MOD // i * inv[MOD % i] % MOD
    for i in range(2, n+1):
        mu[i] += mu[i-1]
    weight = np.zeros(n+1, np.int64)
    for i in range(1, n+1):
        weight[i] = mu[n // i]

    total = 0
    for s in range(1, bound+1):
        x, required = s, 1
        while x > 1:
            p = prime[x]
            power = 1
            while x % p == 0:
                x //= p
                power *= p
            if p == 2:
                required *= power
            else:
                count = 1
                while power > 1:
                    count += (power - power // p) // 2
                    power //= p*p
                required *= count
        if required > n:
            continue
        ways = 1
        subtotal = weight[required]
        for i in range(1, min(s, n) - required + 1):
            ways = ways * (s - required - i + 1) % MOD * inv[i] % MOD
            subtotal += ways * weight[required + i]
        total = (total + subtotal) % MOD
    return total


if __name__ == "__main__":
    print(solve(10000))
