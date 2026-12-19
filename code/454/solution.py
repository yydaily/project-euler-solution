from math import isqrt
import numpy as np


def small_counts(limit):
    # Number of products b*c and then of their multiples.
    freq = np.zeros(limit+1, dtype=np.int64)
    for b in range(2, isqrt(limit)+1):
        freq[b*(b+1):2*b*b:b] += 1
    counts = freq.copy()
    for k in range(2, limit//6+1):
        counts[k::k] += freq[1:limit//k+1]
    return counts.cumsum()


def unrestricted(x, indices):
    split = int(x**(1/3))
    total = 0
    for b in range(2, split+1):
        total += int(((x//b) // indices[b+1:2*b]).sum())

    # For larger b, enumerate the multiplier first.
    for k in range(1, x//((split+1)**2)+1):
        m = x//k
        full = max(split, isqrt(m//2))
        total += (full-split)*(full+split-1)//2
        b = indices[full+1:isqrt(m)+1]
        total += int((m//b - b).sum())
    return total


def solve(limit):
    bound = isqrt(limit//6)
    mu = [0]*(bound+1)
    if not bound:
        return 0
    mu[1] = 1
    for i in range(1, bound+1):
        if mu[i]:
            for j in range(2*i, bound+1, i):
                mu[j] -= mu[i]

    small = small_counts(min(limit, 1_000_000))
    indices = np.arange(isqrt(limit)+1, dtype=np.int64)
    total = 0
    for d in range(1, bound+1):
        if mu[d]:
            x = limit//(d*d)
            value = int(small[x]) if x < len(small) else unrestricted(x, indices)
            total += mu[d]*value
    return total


if __name__ == "__main__":
    print(solve(10**12))
