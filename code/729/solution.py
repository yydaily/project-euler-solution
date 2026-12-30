from math import sqrt

import numpy as np
from numba import njit


@njit
def solve(limit):
    # Duval's enumeration, with 0 denoting the positive inverse.
    word = np.zeros(limit, dtype=np.int32)
    size = 1
    # Consecutive Lyndon words often share a long prefix.
    x = 0.0
    total = error = 0.0
    while size:
        if size > 1:
            while True:
                old = x
                for j in range(size - 1, -1, -1):
                    root = sqrt(x*x + 4.0)
                    x = (x + (root if word[j] == 0 else -root)) * 0.5
                if abs(x - old) < 1e-14:
                    break
            term = 2 * size * x - error
            updated = total + term
            error = (updated - total) - term
            total = updated
        for i in range(size, limit):
            word[i] = word[i - size]
        size = limit
        while size and word[size - 1] == 1:
            size -= 1
        if size:
            word[size - 1] = 1
    return total


if __name__ == "__main__":
    print(f"{solve(25):.4f}")
