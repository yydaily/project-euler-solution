from math import asin, pi, sqrt
from numba import njit
import numpy as np


@njit
def area(length, count, size):
    # x = 1/(2R); the longest edge may use the major arc.
    hi = 1.0/length[0]
    angle = count[0]*pi/2
    for i in range(1, size):
        angle += count[i]*asin(length[i]*hi)
    outside = angle < pi
    lo = 0.0
    for _ in range(44):
        x = (lo+hi)/2
        angle = 0.0
        for i in range(size):
            sign = -1 if outside and i == 0 else 1
            angle += sign*count[i]*asin(length[i]*x)
        if (outside and angle > 0) or (not outside and angle < pi):
            lo = x
        else:
            hi = x

    x = (lo+hi)/2
    value = 0.0
    for i in range(size):
        y = length[i]*x
        sign = -1 if outside and i == 0 else 1
        value += sign*count[i]*length[i]*sqrt(max(0.0, 1-y*y))
    return value/(4*x)


@njit
def partitions(extra, cap, left, size, length, count, fact):
    if extra == 0:
        length[size], count[size] = 1, left
        return area(length, count, size+1)/fact[left]
    total = 0.0
    for d in range(min(cap, extra), 0, -1):
        length[size] = d+1
        for t in range(1, extra//d+1):
            if d == 1 and t < extra:
                continue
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
