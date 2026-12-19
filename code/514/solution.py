from math import gcd, fsum
import numpy as np


def expected(n):
    size = n + 1
    y, x = np.indices((size, size)).reshape(2, -1)
    empty = (n / size) ** np.arange(size * size + 1)
    hit = 1 - empty[:size+1]
    span = np.convolve(hit, hit)[:size+1]
    terms = []
    for u in range(1, size):
        for v in range(size):
            if gcd(u, v) != 1:
                continue
            # Lines are ordered by height u*y - v*x, shifted to start at 0.
            counts = np.bincount(u*y + v*(n-x))
            index = np.flatnonzero(counts >= 2)
            below = counts.cumsum()[index] - counts[index]
            weight = (u+v)*n - 2*index
            terms.append(np.sum(weight * empty[below] * span[counts[index]]))
    return fsum(terms)


if __name__ == "__main__":
    print(f"{expected(100):.5f}")
