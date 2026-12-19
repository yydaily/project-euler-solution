import numpy as np
from numba import njit


@njit
def expected(m, n):
    low, high = n+5, m+5
    width = high-low+1
    rhs = high+1
    a = np.zeros((rhs, rhs+1))
    for d in range(rhs):
        a[d, d] = width**2
        a[d, rhs] = width**2*(low+high)/2
        for z in range(-high, high-d-low+1):
            left = max(low, max(low-d, 0)-z)
            right = min(high, high-d-z)
            ways = max(0, right-left+1)
            a[d, abs(z)] -= ways
            if z > 0:
                a[d, rhs] -= z*ways

    # Eliminate every variable except the zero gap.
    for k in range(high, 0, -1):
        for i in range(k):
            if not a[i, k]:
                continue
            factor = a[i, k]/a[k, k]
            for j in range(k):
                a[i, j] -= factor*a[k, j]
            a[i, rhs] -= factor*a[k, rhs]
    return a[0, rhs]/a[0, 0] - 5


def solve(k):
    return sum(expected(m, n) for m in range(2, k+1) for n in range(1, m))


if __name__ == "__main__":
    print(f"{solve(100):.2f}")
