"""Weighted divisor inversion on the distinct quotients of N. Requires NumPy."""
from math import isqrt

import numpy as np

MOD = 10**8


def sums(n):
    # Sums of 1, i and i^2. Reduce the numerators before exact division.
    r = n % (6 * MOD)
    t = r * (r + 1)
    return n % MOD, t // 2 % MOD, (t % (6 * MOD) * (2*r + 1) % (6 * MOD)) // 6


def weighted(n):
    p = pow(2, n, MOD)
    x = n % MOD
    a, b, c = sums(n)
    return ((p - 1 - a) % MOD, ((x-1)*p + 1 - b) % MOD,
            ((x*x - 2*x + 3) % MOD * p - 3 - c) % MOD)


def prefixes(bound):
    h = np.zeros(bound + 1, dtype=np.int64)
    h[1] = 1
    step = 1
    while step < bound:
        size = min(step, bound - step)
        h[step+1:step+1+size] = h[1:size+1] * pow(2, step, MOD) % MOD
        step *= 2
    h[1:] -= 1
    prime = np.ones(bound // 2 + 1, dtype=bool)
    for p in range(2, isqrt(bound // 2) + 1):
        if prime[p]:
            prime[p*p::p] = False
    for p in np.flatnonzero(prime[2:]) + 2:
        h[p::p] -= h[1:bound//p+1].copy()
    index = np.arange(bound + 1, dtype=np.int64)
    table = np.empty((3, bound + 1), dtype=np.int32)
    for j in range(3):
        h %= MOD
        table[j] = h.cumsum() % MOD
        if j < 2:
            h *= index
    return table


def solve(n):
    side = n + 1
    root = isqrt(n)
    bound = min(n, 6_000_000)
    small = prefixes(bound)
    cutoff = n // (bound + 1)
    large = np.zeros((3, cutoff + 1), dtype=np.int64)
    ids = np.arange(root + 1, dtype=np.int64)
    power = (np.ones_like(ids), ids, ids**2 % MOD)
    high = sums(n // np.maximum(1, ids))
    low = sums(ids)
    for k in range(cutoff, 0, -1):
        x = n // k
        r = isqrt(x)
        q = x // ids[1:r+1]
        split = cutoff // k
        top = min(root // k, r)
        w = weighted(x)
        for j in range(3):
            # Split the convolution at sqrt(x), subtracting the overlap once.
            a = large[j, 2*k:(split+1)*k:k] * power[j][2:split+1]
            b = small[j, q[split:]] * power[j][split+1:r+1]
            y = np.empty(r+1, dtype=np.int64)
            y[1:top+1] = high[j][k:(top+1)*k:k]
            y[top+1:] = low[j][q[top:]]
            y[0] = 0
            y[1:] -= low[j][r]
            # Sum h(t)t^j (S_j(floor(x/t))-S_j(r)) by parts.
            y[1:r] -= y[2:r+1].copy()
            c = small[j, 1:r+1] * y[1:]
            large[j, k] = (w[j] - (a % MOD).sum() - (b % MOD).sum()
                           - (c % MOD).sum()) % MOD

    def prefix(t):
        return small[:, t] if t <= bound else large[:, n // t]

    w0, w1, _ = weighted(n)
    cells = side**2
    result = pow(2, cells, MOD) - 1 - cells - 2 * side * (side*w0 - w1)
    left = 1
    previous = (0, 0, 0)
    while left <= n:
        q = n // left
        end = n // q
        current = tuple(map(int, prefix(end)))
        u, v = side * q, q * (q + 1) // 2
        a, b, c = (x - y for x, y in zip(current, previous))
        result -= 2 * (u*u*a - 2*u*v*b + v*v*c)
        previous = current
        left = end + 1
    return result % MOD


if __name__ == "__main__":
    print(solve(10**11))
