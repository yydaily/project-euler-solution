from math import gcd, fsum
import numpy as np


def expected(n):
    size = n + 1
    axis = np.arange(size)
    empty = (n / size) ** np.arange(size * size + 1)
    hit = 1 - empty[:size+1]
    span = np.convolve(hit, hit)[:size+1]
    terms = []
    for u in range(1, size):
        for v in range(u+1):
            if gcd(u, v) != 1:
                continue
            # Pair opposite lines i and height-i, and swap u and v.
            height = (u+v)*n
            factor = 2 if 0 < v < u else 1
            counts = np.bincount((u*axis[:, None] + v*axis).ravel())[:(height+1)//2]
            index = np.flatnonzero(counts >= 2)
            k = counts[index]
            below = counts.cumsum()[index] - k
            above = size*size - below - k
            terms.append(factor*np.sum((height - 2*index)
                                       * (empty[below] - empty[above]) * span[k]))
    return fsum(terms)


if __name__ == "__main__":
    print(f"{expected(100):.5f}")
