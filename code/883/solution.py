import numpy as np
from numba import njit


@njit
def sector(limit):
    x = 1
    while x*x <= limit:
        x += 1
    y = x - 1
    count = 0
    for i in range(1, x):
        while i*i + i*y + y*y > limit:
            y -= 1
        count += y + 1
    return count


@njit
def solve(n):
    factor = np.zeros(n+1, np.int32)
    for p in range(2, n+1):
        if factor[p] == 0:
            for j in range(p, n+1, p):
                factor[j] = p

    w = np.zeros(n+1, np.int64)
    v = np.zeros(n+1, np.int64)
    for i in range(1, n+1):
        t = i
        power = 1
        while t % 3 == 0:
            t //= 3
            power += 2
        delta = 1 if t % 3 == 1 else -1
        tau = 1
        while t > 1:
            p = factor[t]
            e = 1
            while t % p == 0:
                t //= p
                e += 2
            tau *= e
            if p % 3 == 1:
                delta *= e
        w[i] = 3 * ((tau + delta) // 2) - 2
        v[i] = 3 * tau * power - 2 - w[i]

    total = 0
    for i in range(1, n+1):
        for j in range(2*i, n+1, i):
            w[j] -= w[i]
            v[j] -= v[i]
        limit = n*n // (i*i)
        if w[i]:
            total += w[i] * sector(limit)
        if v[i]:
            total += v[i] * sector(limit // 3)
    return 2 * total


if __name__ == "__main__":
    print(solve(2000000))
