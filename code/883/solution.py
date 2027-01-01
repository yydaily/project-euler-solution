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
    weights = np.ones(n+1, np.int32)
    for p in range(2, n+1):
        if weights[p] == 1:
            for j in range(p, n+1, p):
                weights[j] *= 2

    total = sector(n*n)
    for i in range(2, n+1):
        limit = n*n // (i*i)
        if i % 3 != 1:
            limit //= 3
        total += 3 * weights[i] * sector(limit)
    return 2 * total


if __name__ == "__main__":
    print(solve(2000000))
