import numpy as np
from numba import njit


@njit
def ctz(i):
    n = 0
    while i % 2 == 0:
        n += 1
        i //= 2
    return n


@njit
def solve(n):
    top = 0
    while (1 << (top+1)) <= n:
        top += 1
    bad = np.zeros(1 << max(top-1, 0), dtype=np.uint8)
    # Sieve odd polynomial multiples of each nonconstant odd square.
    for d in range(1, (top-1)//2+1):
        for u in range((1 << d)+1, 1 << (d+1), 2):
            square = 0
            for j in range(d+1):
                square |= ((u >> j) & 1) << (2*j)
            v = square
            bad[v//2] = 1
            for i in range(1, 1 << (top-2*d-1)):
                v ^= square << (ctz(i)+1)
                bad[v//2] = 1

    total = n+1
    degree = 0
    for u in range(1, n//2+1, 2):
        if bad[u//2]:
            continue
        # The degree never decreases as u increases.
        while (2 << degree) <= u:
            degree += 1
        v = left = right = 0
        for i in range(1, 1 << ((top-degree)//2+1)):
            v ^= u << (2*ctz(i))
            left += v <= n
            right += v <= n//2
        total += left*right
    return total


if __name__ == "__main__":
    print(solve(10000000))
