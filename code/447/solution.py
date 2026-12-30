from math import isqrt
import numpy as np

MOD = 1_000_000_007


def triangle(x):
    y = x % MOD
    return y * (y+1) // 2 % MOD


def mobius(limit):
    prime = np.ones(limit+1, dtype=bool)
    mu = np.ones(limit+1, dtype=np.int8)
    root = isqrt(limit)
    for p in range(2, root+1):
        if prime[p]:
            prime[p*p::p] = False
            mu[p*p::p*p] = 0
            mu[p::p] *= -1
    # Each d <= limit has at most one prime factor above root.
    large = np.flatnonzero(prime[root+1:]) + root + 1
    for k in range(1, limit//(root+1)+1):
        end = large.searchsorted(limit//k, side="right")
        mu[k * large[:end]] *= -1
    return mu


def solve(n):
    cutoff = min(1_000_000, n)
    sigma = np.zeros(cutoff+1, dtype=np.int64)
    for i in range(1, isqrt(cutoff)+1):
        sigma[i*i::i] += i + np.arange(i, cutoff//i+1)
        sigma[i*i] -= i
    small = sigma.cumsum() % MOD

    bound = isqrt(n)
    mu = mobius(bound)
    split = isqrt(n//(cutoff+1))
    block = 250_000
    total = -triangle(n)
    for d in range(1, split+1):
        if not mu[d]:
            continue
        x = n//(d*d)
        root = isqrt(x)
        t = -root * triangle(root)
        for start in range(1, root+1, block):
            i = np.arange(start, min(root+1, start+block), dtype=np.int64)
            q = x//i
            t += int(((i*q) % MOD + triangle(q)).sum())
        total += int(mu[d]) * d * (t % MOD)

    for start in range(split+1, bound+1, block):
        end = min(bound+1, start+block)
        d = np.arange(start, end, dtype=np.int64)
        total += int((mu[start:end] * d * small[n//(d*d)] % MOD).sum())
    return total % MOD


if __name__ == "__main__":
    print(solve(10**14))
