import numpy as np
from numba import njit


@njit
def solve(q):
    bits = np.zeros((q+7)//8, dtype=np.uint8)
    bits[0] = 2
    for i in range(1, q//2 + 1):
        pos = i*i % q + 1
        if pos < q:
            bits[pos//8] |= 1 << (pos % 8)

    top, high = (q-1)//8, 1 << ((q-1) % 8)
    mask = 255 if bits[top] & high else 0
    value = (bits[top] ^ mask) & (2*high - 1)
    for i in range(top-1, -1, -1):
        value = (256*value + (bits[i] ^ mask)) % 1000000007
    return value


if __name__ == "__main__":
    print(solve(74207281))
