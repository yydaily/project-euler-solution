from math import isqrt

import numpy as np


def solve(limit):
    root = isqrt(limit)
    mu = np.ones(root + 1, dtype=np.int64)
    prime = np.ones(root + 1, dtype=bool)
    for p in range(2, root + 1):
        if prime[p]:
            prime[2*p::p] = False
            mu[p::p] *= -1
            mu[p*p::p*p] = 0

    # The two ranges store x <= root and x = limit // i in increasing order.
    end = root + limit // (root + 1) + 1
    x = np.arange(end)
    x[root+1:] = limit // (end - x[root+1:])
    dp = x.copy()
    for d in range(2, root + 1):
        if mu[d]:
            start = x.searchsorted(d*d)
            dp[start:] += mu[d] * (x[start:] // (d*d))
    singles = dp[:root+1].copy()

    for f in range(root, 1, -1):
        if not mu[f]:
            continue
        # Add all multiplicities of the new smallest factor. Read old states first.
        start = x.searchsorted(f*f)
        y = x[start:] // f
        extra = np.zeros_like(y)
        while y.size:
            idx = np.where(y <= root, y, end - limit // y)
            extra[-len(y):] += dp[idx] - singles[f-1]
            y = y[y.searchsorted(f*f):] // f
        dp[start:] += extra
    return int(dp[-1]) - 1  # Exclude the singleton 1.


if __name__ == "__main__":
    print(solve(10**10))
