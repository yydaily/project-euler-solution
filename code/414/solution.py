"""Evaluate all difference pairs in parallel with NumPy."""
import numpy as np


def total(b):
    x, y = np.tril_indices(b)
    x, y = x.astype(np.int32), y.astype(np.int32)
    u, v = np.minimum(x, b-x), np.minimum(y-1, b-1-y)
    a = b - 1 - np.minimum(u, v)
    c = np.maximum(b-u, b-2-v) - np.maximum(u, v)
    edge = y == 0
    a[edge] = np.maximum(x[edge]-1, b-x[edge])
    c[edge] = b - 1 - a[edge]
    a[0] = c[0] = 0
    jump = a * (a + 1) // 2 + c
    weight = 120 * y * (x-y) - 20
    weight[x == y] = 30 * x[x == y] - 10
    weight[edge] = 20 * x[edge] - 10
    weight[0] = 0
    weight = weight.astype(np.int64) * (b-x)
    # Double the length of each jump until all states reach the fixed pair.
    distance = (jump != np.arange(len(x), dtype=np.int32)).astype(np.int32)
    while True:
        extra = distance[jump]
        if not extra.any():
            break
        distance += extra
        jump = jump[jump]
    return sum(int(w @ (d + 1)) for w, d in zip(np.array_split(weight, 32), np.array_split(distance, 32))) - 1


if __name__ == "__main__":
    print(sum(total(6*k + 3) for k in range(2, 301)) % 10**18)
