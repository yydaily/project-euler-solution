from math import isqrt
import numpy as np
from numba import njit

MOD = 10**9 + 7


@njit
def squares(k):
    return k*(k+1) % MOD * (2*k+1) % MOD * 166666668 % MOD


@njit
def visit(primes, prime, n, start, mask):
    total = 0
    if mask != 0 and mask % 2 == 0:
        for i in range(start, len(primes)):
            p = primes[i]
            if p*p > n:
                break
            q = p ^ mask
            if q > p and prime[q] and p*q <= n:
                limit = int((n // (p*q)) ** 0.5)
                total += p*q % MOD * squares(limit) % MOD
    for i in range(start, len(primes)):
        p = primes[i]
        if p > 50000 or p*p*p > n:
            break
        total += p * visit(primes, prime, n//p, i+1, mask ^ p) % MOD
    return total % MOD


def solve(n):
    root = isqrt(n)
    prime = np.ones(1 << root.bit_length(), dtype=np.bool_)
    prime[:2] = False
    for p in range(2, isqrt(len(prime)-1)+1):
        if prime[p]:
            prime[p*p::p] = False
    primes = np.flatnonzero(prime[:root+1])
    return (squares(root) + visit(primes, prime, n, 0, 0)) % MOD


if __name__ == "__main__":
    print(solve(10**14))
