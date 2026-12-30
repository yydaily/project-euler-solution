from math import isqrt
import numpy as np

MOD = 10**9


def small_sums(limit):
    root = isqrt(limit)
    prime = np.ones(limit+1, dtype=bool)
    for p in range(2, root+1):
        if prime[p]:
            prime[p*p::p] = False
    primes = np.flatnonzero(prime[2:]) + 2
    cut = primes.searchsorted(root, side="right")
    small, large = primes[:cut], primes[cut:]

    # For p > root, each index p*k has a unique large prime and k <= root.
    def batches():
        for k in range(1, root+1):
            stop = large.searchsorted(limit//k, side="right")
            if not stop:
                break
            yield k, large[:stop]

    # Add prime powers in binary groups of exponents.
    sigma = np.ones(limit+1, dtype=np.int64)
    sigma[0] = 0
    for p in small:
        q = int(p)
        while q <= limit:
            sigma[q::q] += q * sigma[1:limit//q+1]
            q *= q
    for k, ps in batches():
        sigma[ps*k] = (1 + ps) * sigma[k]

    t = sigma.cumsum() % MOD
    delta = np.diff(t*t % MOD, prepend=0)
    for p in small:
        delta[p::p] = (delta[p::p] - p*delta[1:limit//p+1]) % MOD
    for k, ps in batches():
        delta[ps*k] = (delta[ps*k] - ps*delta[k]) % MOD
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
