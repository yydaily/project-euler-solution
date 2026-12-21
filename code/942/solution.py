import numpy as np
from numba import njit


@njit
def solve(q):
    square = np.zeros(q, dtype=np.uint8)
    for i in range(1, q//2 + 1):
        square[i*i % q] = 1
    complement = square[q-2]
    value = 0
    for i in range(q-1, -1, -1):
        bit = i if i < 2 else square[i-1]
        value = (2*value + (bit ^ complement)) % 1000000007
    return value


if __name__ == "__main__":
    print(solve(74207281))
