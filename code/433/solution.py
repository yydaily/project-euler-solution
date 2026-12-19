from math import isqrt
import numpy as np


def mobius(limit):
    mu = np.ones(limit + 1, dtype=np.int64)
    prime = bytearray(b'\x01') * (limit + 1)
    for p in range(2, limit + 1):
        if prime[p]:
            prime[p+p::p] = bytes(limit//p - 1)
            mu[p::p] *= -1
            mu[p*p::p*p] = 0
    return mu


def floor_sum(n, m, a, b):
    # Sum floor((a*i+b)/m), 0 <= i < n, on batches of independent inputs.
    result = 0
    while len(n):
        q, a = np.divmod(a, m)
        r, b = np.divmod(b, m)
        result += int((q * (n*(n-1)//2) + r*n).sum())
        y = a*n + b
        keep = y >= m
        n, b = np.divmod(y[keep], m[keep])
        m, a = a[keep], m[keep]
    return result


def count(x, a, b):
    # Count u >= a, 1 <= v < u, a*u + b*v <= x.
    top, rem = np.divmod(x, a)
    full = np.maximum(a-1, x//(a+b))
    total = int(((full-a+1)*(full+a-2)//2).sum())
    total += floor_sum(top-full, b, a, rem)
    diagonal = np.minimum(a-1, (x-a*a)//b)
    return 2*total - int(diagonal.sum())


def solve(n):
    mu = mobius(n//5)
    prefix = mu.cumsum()
    pairs = 0
    d = 1
    while d <= n//5:
        x = n//d
        end = n//x
        weight = int(prefix[end] - prefix[d-1])
        d = end+1
        if not weight:
            continue
        size = isqrt(x)
        for first in range(2, size+1, 128):
            aa = np.arange(first, min(first+128, size+1), dtype=np.int64)
            a = np.repeat(aa, aa-1)
            starts = np.cumsum(aa-1) - (aa-1)
            b = np.arange(1, len(a)+1) - np.repeat(starts, aa-1)
            pairs += weight * count(x, a, b)
    lower = n*(n+1)//2 + (n-1)**2//4 + 2*pairs
    return 2*lower - n + n*(n-1)//2


if __name__ == "__main__":
    print(solve(5_000_000))
