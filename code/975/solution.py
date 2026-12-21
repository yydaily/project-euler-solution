from math import cos, fsum, isqrt, pi
import numpy as np
from numba import njit


def extrema(a, b):
    s, d = a+b, b-a
    den = s*d
    first = set(range(2*d, den, 2*d))
    second = set(range(s, den, 2*s))
    heights = [0.0]
    for t in sorted(first ^ second):
        x = cos(pi*((a*t) % (2*den))/den)
        y = cos(pi*((b*t) % (2*den))/den)
        heights.append(0.5 - (b*x+a*y)/(2*s))
    return heights + [1.0]


@njit
def trace(x, y):
    i = j = dx = dy = 1
    up = True
    z = 0.0
    total = error = 0.0
    while True:
        u, v = x[i], y[j]
        if u == v:
            assert u == 1
            return total + (1-z)
        if (u < v) == up:
            h = u
            dy = -dy
        else:
            h = v
            dx = -dx
        i += dx
        j += dy
        change = abs(h-z)-error
        temp = total+change
        error = (temp-total)-change
        total = temp
        up = not up
        z = h


def path(a, b, c, d):
    return trace(np.array(extrema(a, b)), np.array(extrema(c, d)))


def solve(low, high):
    primes = [p for p in range(low, high+1)
              if all(p % k for k in range(2, isqrt(p)+1))]
    return fsum(path(p, q, p, 2*q-p) for q in primes for p in primes if p < q)


if __name__ == "__main__":
    print(f"{solve(500, 1000):.5f}")
