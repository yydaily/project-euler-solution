import numpy as np
from numba import njit

MOD = 10**9


@njit
def solve(n):
    width = int(n**0.5) + 3
    a = np.zeros((width, width*width//2), dtype=np.int64)
    b = np.zeros_like(a)
    history = np.zeros(width, dtype=np.int64)
    q = history[0] = 1
    for t in range(1, n):
        row = t % width
        if t >= 3:
            s = (t-2) % width
            a[row, 0] = b[row, 0] = (history[(t-3) % width] + 4*a[s, 0] + 2*a[s, 1] + b[s, 1]) % MOD
        q = (3*q + 3*a[row, 0]) % MOD
        history[row] = q
        level = 1
        while ((level+2)*(level+3)//2 <= t
               and t+(level+1)*(level+2)//2 <= n):
            s = (t-level-2) % width
            first = level*(level-1)//2 + 1
            last = first + level - 1
            for i in range(first, last+1):
                edge = int(i == last)
                down = i-level+1-edge
                up = i+level+1
                j = i+1-edge
                a[row, i] = (a[s, i] + b[s, last+1] + a[s, up] +
                             a[s, down] + b[s, first] + a[s, j]) % MOD
                b[row, i] = (b[s, i] + b[s, up] + b[s, down] + b[s, j] +
                             (1+edge)*(a[s, last+1] + a[s, first])) % MOD
            level += 1
    return q


if __name__ == "__main__":
    print(f"{solve(10000):09d}")
