from math import asin, cos, pi, sin, sqrt
from numba import njit
import numpy as np


@njit
def area(length, count, size):
    # t is the actual half-angle of the longest edge, including a major arc.
    longest = length[0]
    angle = count[0]*pi/2
    for i in range(1, size):
        angle += count[i]*asin(length[i]/longest)

    if angle < pi:
        lo, hi = pi/2, pi
        for _ in range(50):
            t = (lo+hi)/2
            x = sin(t)/longest
            angle = t
            for i in range(1, size):
                angle += count[i]*asin(length[i]*x)
            if angle < pi:
                lo = t
            else:
                hi = t
        t = (lo+hi)/2
    else:
        # The angle sum is increasing and concave here. Newton from below.
        t = 0.0
        for _ in range(50):
            x = sin(t)/longest
            angle = count[0]*t
            slope = 0.0
            for i in range(1, size):
                y = length[i]*x
                angle += count[i]*asin(y)
                slope += count[i]*length[i]/sqrt(1-y*y)
            if pi-angle <= 1e-14:
                break
            t = min(pi/2, t + (pi-angle)/(count[0]+cos(t)*slope/longest))

    x = sin(t)/longest
    value = count[0]*longest*cos(t)
    for i in range(1, size):
        y = length[i]*x
        value += count[i]*length[i]*sqrt(1-y*y)
    return value/(4*x)


@njit
def partitions(extra, cap, left, size, length, count, fact):
    if extra == 0:
        length[size], count[size] = 1, left
        return area(length, count, size+1)/fact[left]
    total = 0.0
    for d in range(min(cap, extra), 0, -1):
        length[size] = d+1
        for t in range(extra if d == 1 else 1, extra//d+1):
            count[size] = t
            total += partitions(extra-d*t, d-1, left-t, size+1,
                                length, count, fact)/fact[t]
    return total


@njit
def solve(limit):
    fact = np.ones(2*limit+1)
    for i in range(1, len(fact)):
        fact[i] = fact[i-1]*i
    length = np.empty(limit, dtype=np.int64)
    count = np.empty_like(length)
    total = 0.0
    for n in range(3, limit+1):
        ways = fact[2*n-4]/fact[n-1]/fact[n-3]
        total += partitions(n-3, n-3, n, 0, length, count, fact)*fact[n]/ways
    return total


if __name__ == "__main__":
    print(f"{solve(50):.6f}")
