from math import isqrt

import numpy as np


def mobius(n):
    root = isqrt(n)
    prime = np.ones(n+1, dtype=bool)
    prime[:2] = False
    mu = np.ones(n+1, dtype=np.int8)
    mu[0] = 0
    for p in range(2, root + 1):
        if prime[p]:
            prime[p*p::p] = False
            mu[p::p] *= -1
            mu[p*p::p*p] = 0

    # An index has at most one prime factor above sqrt(n).
    large = np.flatnonzero(prime[root+1:]) + root + 1
    for k in range(1, root + 1):
        stop = large.searchsorted(n//k, side="right")
        mu[large[:stop]*k] = -mu[k]
    return mu


def within(prefix):
    n = len(prefix)
    size = 1 << (n-1).bit_length()
    order = np.arange(size, dtype=np.int32)
    order[:n] = prefix.argsort(kind="stable")
    total = 0
    half = size//2
    while half:
        right = (order & half) != 0
        pos = np.flatnonzero(~right)
        total += int(pos.sum()) - size//2*(size-half-1)//2
        if half > 1:
            order = np.concatenate((order[pos], order[right]))
        half //= 2
    return total


def inversions(prefix):
    # Count inversions between blocks by histogram, and within each by
    # stable sorting and partitioning its permutation.
    if len(prefix) < 2:
        return 0
    offset = int(prefix.min())
    freq = np.zeros(int(prefix.max()) - offset + 1, dtype=np.int32)
    top = int(prefix[0]) - offset
    above = total = 0
    block = 1 << 15
    for start in range(0, len(prefix), block):
        values = prefix[start:start+block]
        total += within(values)
        low = int(values.min())
        counts = np.bincount(values - low)
        a = low - offset
        b = a + len(counts)
        # Each earlier value pairs with all strictly smaller current values.
        if b < top:
            above += int(freq[b:top].sum())
        else:
            above -= int(freq[top:b].sum())
        total += len(values) * above
        total += int(freq[a+1:b] @ counts[:-1].cumsum())
        freq[a:b] += counts
        top = b
    return total


def solve(n):
    mu = mobius(n)
    total = n*(n+1)//2
    for sign in (1, -1):
        steps = np.array([0, 100, -99], dtype=np.int8)[mu*sign]
        total -= inversions(steps.cumsum(dtype=np.int32))
    return total


if __name__ == "__main__":
    print(solve(20_000_000))
