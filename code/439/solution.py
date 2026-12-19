from math import isqrt
import numpy as np

MOD = 10**9


def small_sums(limit):
    # Add both divisors in each factor pair, counting a square root once.
    sigma = np.zeros(limit+1, dtype=np.int64)
    for i in range(1, isqrt(limit)+1):
        sigma[i*i::i] += i + np.arange(i, limit//i+1, dtype=np.int64)
        sigma[i*i] -= i
    t = sigma.cumsum() % MOD
    delta = np.diff(t*t % MOD, prepend=0)
    # Invert the weighted divisor sum, one prime at a time.
    prime = np.ones(limit+1, dtype=bool)
    for p in range(2, isqrt(limit)+1):
        if prime[p]:
            prime[p*p::p] = False
    for p in np.flatnonzero(prime[2:]) + 2:
        delta[p::p] = (delta[p::p] - p*delta[1:limit//p+1]) % MOD
    return delta.cumsum() % MOD


def triangle(x):
    y = x % (2*MOD)
    return y*(y+1)//2 % MOD


def solve(n):
    limit = min(n, 2_000_000)
    small = small_sums(limit)
    if n <= limit:
        return int(small[n])
    large = np.zeros(n//(limit+1)+1, dtype=np.int64)
    indices = np.arange(1, isqrt(n)+1, dtype=np.int64)
    delta = np.diff(small[:len(indices)+1])
    for i in range(len(large)-1, 0, -1):
        x = n//i
        root = isqrt(x)
        d = indices[:root]
        q = x//d
        tail = triangle(q) - triangle(root)
        t = int((d*q + tail).sum()) % MOD
        value = t*t - int((tail * delta[:root] % MOD).sum())
        # Subtract d*S(x//d) for 2 <= d <= root.
        cut = min(root, x//(limit+1))
        value -= int((d[1:cut] * large[i*d[1:cut]] % MOD).sum())
        value -= int((d[cut:] * small[q[cut:]] % MOD).sum())
        large[i] = value % MOD
    return int(large[1])


if __name__ == "__main__":
    print(solve(10**11))
