import numpy as np
from numba import njit


@njit
def solve(n):
    # Group absolute coordinate pairs by the magnitude of the diagonal.
    pairs = np.zeros((n+2, 2*n+1, 2), dtype=np.int32)
    counts = np.zeros(n+2, dtype=np.int32)
    for u in range(n+1):
        for v in range(n+1):
            d = u*v
            if d <= n+1:
                pairs[d, counts[d], 0] = u
                pairs[d, counts[d], 1] = v
                counts[d] += 1

    total = 2  # zero and identity
    for a in range(-n, 1):
        for b in range(a, (1-a)//2 + 1):
            c = 1-a-b
            if c > n+1:
                continue
            ranks = (1 if c <= n else 0) + (1 if a >= 1-n else 0)
            ways = ranks * (3 if a == b or b == c else 6)
            for i in range(counts[abs(a)]):
                x, u = pairs[abs(a), i]
                for j in range(counts[abs(b)]):
                    y, v = pairs[abs(b), j]
                    if x*v > n or y*u > n:
                        continue
                    for k in range(counts[c]):
                        z, w = pairs[c, k]
                        if max(x, y)*w <= n and z*max(u, v) <= n:
                            # Fix the positive sign on the last left coordinate.
                            total += ways * (2 if x+u else 1) * (2 if y+v else 1)
    return total


if __name__ == "__main__":
    print(solve(200))
