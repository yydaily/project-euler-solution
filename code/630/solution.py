from math import gcd

import numpy as np
from numba import njit


@njit
def solve(n):
    points = np.empty((n, 2), np.int64)
    state = 290797
    for i in range(n):
        for j in range(2):
            state = state*state % 50515093
            points[i, j] = state % 2000 - 1000

    keys = np.empty(n*(n-1)//2, np.int64)
    size = 0
    for i in range(n):
        x, y = points[i]
        for j in range(i):
            dx, dy = x-points[j, 0], y-points[j, 1]
            g = gcd(dx, dy)
            if not g:
                continue
            if dx < 0 or (dx == 0 and dy < 0):
                g = -g
            dx, dy = dx//g, dy//g
            direction = dx*4096+dy+2048
            keys[size] = (direction << 23) + dx*y-dy*x + (1 << 22)
            size += 1

    keys[:size].sort()
    lines = parallel = group = 0
    previous = -1
    for key in keys[:size]:
        if key == previous:
            continue
        if key >> 23 != previous >> 23:
            parallel += group*group
            group = 0
        previous = key
        group += 1
        lines += 1
    return lines*lines-parallel-group*group


if __name__ == "__main__":
    print(solve(2500))
