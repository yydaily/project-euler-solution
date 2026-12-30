from math import isqrt

import numpy as np


def solve(limit):
    # A unique squarefree scale s gives sides s*x^2, s*x*(x+h), s*(x+h)^2.
    split = min(16000, limit // 3)
    cap = min(12_000_000, limit // 3)
    free = np.ones(cap + 1, dtype=np.int32)
    free[0] = 0
    for d in range(2, isqrt(cap) + 1):
        free[d*d::d*d] = 0
    scales = np.flatnonzero(free[:split+1])
    np.cumsum(free, out=free)

    # For h > 0, x must exceed phi*h. Use floor roots throughout.
    h = np.arange(isqrt(limit // 13) + 1)
    low = (h + np.sqrt(5*h*h).astype(np.int64)) // 2 + 1
    linear, square = 3*h, 3*h*h
    total = 0
    for s in scales:
        bound = limit // int(s)
        stop = isqrt(bound // 13) + 1
        roots = np.sqrt(12*bound - square[:stop]).astype(np.int64)
        high = (roots - linear[:stop]) // 6
        total += int(np.maximum(0, high - low[:stop] + 1).sum())

    # Larger scales leave fewer pairs. Use Mobius inversion above the table.
    root = isqrt(limit // 3)
    mu = np.ones(root + 1, dtype=np.int8)
    prime = np.ones(root + 1, dtype=bool)
    for p in range(2, root + 1):
        if prime[p]:
            prime[2*p::p] = False
            mu[p::p] *= -1
            mu[p*p::p*p] = 0
    mu[0] = 0
    prefix = np.cumsum(mu, dtype=np.int32)
    max_cut = 1 << (((limit // 3).bit_length() + 2) // 3)
    d = np.flatnonzero(mu[1:max_cut+1]) + 1
    indices = np.arange(1, max_cut + 1)
    squares, signs = d*d, mu[d]
    bound = limit // (split + 1)
    for t in range(isqrt(bound // 13) + 1):
        high = (isqrt(12*bound - 3*t*t) - 3*t) // 6
        x = np.arange(low[t], high + 1)
        upper = limit // (3*x*(x+t) + t*t)
        cut = len(upper) - np.searchsorted(upper[::-1], cap, side="right")
        total += int(free[upper[cut:]].sum()) - len(x) * int(free[split])
        for u in upper[:cut]:
            # Count pairs d^2*j <= u directly for small d and by j for the rest.
            split_d = 1 << ((int(u).bit_length() + 2) // 3)
            end = d.searchsorted(split_d, side="right")
            total += int(((u // squares[:end]) * signs[:end]).sum())
            last = int(u) // (split_d + 1)**2
            roots = np.sqrt(u // indices[:last]).astype(np.int64)
            total += int(prefix[roots].sum()) - last * int(prefix[split_d])
    return total


if __name__ == "__main__":
    print(solve(25_000_000_000_000))
