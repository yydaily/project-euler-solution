from math import sqrt

import numpy as np
from numba import njit

MASK = (1 << 26)-1


@njit
def closest(a, buf, l, r):
    if r-l < 2:
        return 1 << 60
    m = (l+r)//2
    center = a[m] >> 26
    best = min(closest(a, buf, l, m), closest(a, buf, m, r))

    # Merge by y, then reuse the buffer for the central strip.
    i, j = l, m
    for k in range(l, r):
        if j == r or (i < m and (a[i] & MASK) <= (a[j] & MASK)):
            buf[k] = a[i]
            i += 1
        else:
            buf[k] = a[j]
            j += 1
    for k in range(l, r):
        a[k] = buf[k]
    size = 0
    for k in range(l, r):
        x, y = a[k] >> 26, a[k] & MASK
        if (x-center)**2 >= best:
            continue
        for t in range(size-1, -1, -1):
            dy = y-(buf[t] & MASK)
            if dy*dy >= best:
                break
            dx = x-(buf[t] >> 26)
            best = min(best, dx*dx+dy*dy)
        buf[size] = a[k]
        size += 1
    return best


@njit
def solve(n):
    a = np.empty(n, dtype=np.int64)
    s = 290797
    for i in range(n):
        x = s
        s = s*s % 50515093
        a[i] = (x << 26) | s
        s = s*s % 50515093
    a.sort()
    # Try a bounded x sweep before allocating the divide-and-conquer buffer.
    best, budget = 1 << 60, 8*n
    for i in range(1, n):
        x, y = a[i] >> 26, a[i] & MASK
        for j in range(i-1, -1, -1):
            dx = x - (a[j] >> 26)
            if dx*dx >= best:
                break
            if budget == 0:
                return sqrt(closest(a, np.empty_like(a), 0, n))
            budget -= 1
            dy = y - (a[j] & MASK)
            best = min(best, dx*dx + dy*dy)
    return sqrt(best)


if __name__ == "__main__":
    print(f"{solve(2000000):.9f}")
