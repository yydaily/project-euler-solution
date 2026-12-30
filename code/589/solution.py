import numpy as np
from numba import njit


@njit
def expected(m, n):
    low, high = n+5, m+5
    width = high-low+1
    # After halving row zero, a[d, r] stores the symmetric entry (d, d-r).
    a = np.empty((high+1, width))
    rhs = np.empty(high+1)
    for d in range(high+1):
        t = max(0, width-d)
        rhs[d] = width**2*(low+high)/2 - t*(t*t-1)/6
        for r in range(min(d+1, width)):
            j = d-r
            ways = width-d+min(j, low)
            if j > 0:
                ways += max(0, t-j)
            a[d, r] = -ways
        a[d, 0] += width**2
    a[0, 0] *= 0.5
    rhs[0] *= 0.5

    # Eliminate only the lower triangle inside the band.
    for k in range(high, 0, -1):
        size = min(k+1, width)
        for r in range(1, size):
            i = k-r
            factor = a[k, r]/a[k, 0]
            for j in range(size-r):
                a[i, j] -= factor*a[k, r+j]
            rhs[i] -= factor*rhs[k]
    return rhs[0]/a[0, 0] - 5


def solve(k):
    return sum(expected(m, n) for m in range(2, k+1) for n in range(1, m))


if __name__ == "__main__":
    print(f"{solve(100):.2f}")
