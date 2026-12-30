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

    # Each direction stores four times the line count plus 0, 1 or 2 hits.
    groups = np.zeros(1 << 23, np.int16)
    touched = np.empty(n, np.int32)
    duplicate = np.zeros(n, np.bool_)
    lines = total = 0
    for i in range(n):
        x, y = points[i]
        size = 0
        for j in range(i):
            if duplicate[j]:
                continue
            dx, dy = x-points[j, 0], y-points[j, 1]
            g = gcd(dx, dy)
            if not g:
                duplicate[i] = True
                break
            if dx < 0 or (dx == 0 and dy < 0):
                g = -g
            direction = dx//g*4096 + dy//g + 2048
            hits = groups[direction] % 4
            if hits == 0:
                touched[size] = direction
                size += 1
            if hits < 2:
                groups[direction] += 1

        for direction in touched[:size]:
            count, hits = divmod(groups[direction], 4)
            # Exactly one earlier point means a new line.
            if not duplicate[i] and hits == 1:
                total += 2*(lines-count)
                lines += 1
                count += 1
            groups[direction] = 4*count
    return total


if __name__ == "__main__":
    print(solve(2500))
