import numpy as np
from numba import njit

MOD = 1111211113


@njit
def visit(n, s, r, start, primes, weight, inv):
    ways = 1
    subtotal = weight[r]
    for i in range(1, min(s, n)-r+1):
        ways = ways*(s-r-i+1) % MOD
        subtotal += ways*inv[i] % MOD * weight[r+i]
    total = subtotal % MOD

    limit = n//r
    for j in range(start, len(primes)):
        p = primes[j]
        prev, count = 1, (p+1)//2 if p != 2 else 2
        if count > limit:
            break
        power = p
        while count <= limit:
            total += visit(n, s*power, r*count, j+1, primes, weight, inv)
            nxt = count*2 if p == 2 else prev + power*(p-1)//2
            prev, count = count, nxt
            power *= p
    return total % MOD


@njit
def solve(n):
    bound = 2*n
    prime = np.zeros(bound + 1, np.int32)
    primes = []
    for p in range(2, bound + 1):
        if not prime[p]:
            primes.append(p)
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
        inv[i] = inv[i]*inv[i-1] % MOD
    weight = np.zeros(n+1, np.int64)
    for i in range(1, n+1):
        weight[i] = mu[n // i]

    return visit(n, 1, 1, 0, primes, weight, inv)


if __name__ == "__main__":
    print(solve(10000))
