import numpy as np
from numba import njit


@njit
def solve(target, degree=26):
    if target == 1:
        return 2
    target -= 1
    marked = np.zeros(((1 << degree)+63)//64, dtype=np.uint64)
    d = 1
    for i in range(1, 1 << degree):
        if (marked[i >> 6] >> (i & 63)) & 1:
            continue
        p = 2*i+1
        target -= 1
        if target == 0:
            return p
        while 1 << (d+1) <= p:
            d += 1
        if 2*d > degree:
            continue
        # Odd cofactors follow Gray code. Store the product without bit 0.
        product = i
        for j in range(1, 1 << (degree-d)):
            product ^= p*(j & -j)
            marked[product >> 6] |= np.uint64(1) << (product & 63)
    raise ValueError("Increase degree")


if __name__ == "__main__":
    print(solve(5000000))
