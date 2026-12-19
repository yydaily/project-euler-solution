import numpy as np
from numba import njit


@njit
def norm(a):
    return abs(a[0])+abs(a[1])+abs(a[2])


@njit
def subtract(b, a, q):
    return b[0]-q*a[0], b[1]-q*a[1], b[2]-q*a[2]


@njit
def shortest(a, b):
    while True:
        if norm(a) > norm(b):
            a, b = b, a
        if norm(a) == 0:
            return 0
        # Try a large step using the largest coordinate; check both neighbours.
        i = 0 if abs(a[0]) >= abs(a[1]) else 1
        if abs(a[2]) > abs(a[i]):
            i = 2
        q = int(b[i]/a[i]+(0.5 if (b[i] < 0) == (a[i] < 0) else -0.5))
        c = subtract(b, a, q)
        if norm(c) >= norm(b):
            c = subtract(b, a, 1)
            if norm(c) >= norm(b):
                c = subtract(b, a, -1)
                if norm(c) >= norm(b):
                    return norm(a)
        b = c


@njit
def solve(n):
    x, y, z = 0, 0, 1
    r = np.empty(12, dtype=np.int64)
    total = 0
    for _ in range(n):
        for i in range(12):
            r[i] = y
            x, y, z = y, z, (x+y+z) % 10000000
        a = r[0]-r[1], r[2]+r[3], r[4]*r[5]
        b = r[6]-r[7], r[8]+r[9], r[10]*r[11]
        total += shortest(a, b)
    return total


if __name__ == "__main__":
    print(solve(20000000))
