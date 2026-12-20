import numpy as np
from numba import njit

MOD = 1_000_000_007
BASE = 10_000_019


@njit
def solve(n):
    rank = np.zeros(BASE, dtype=np.int32)
    x = 1
    for _ in range(n):
        x = x * 153 % BASE
        rank[x] = 1
    size = 0
    for i in range(BASE):
        if rank[i]:
            size += 1
            rank[i] = size

    tree = np.zeros((size + 1, 6), dtype=np.int32)
    row = np.empty(6, dtype=np.int64)
    total = 0
    x = 1
    for _ in range(n):
        x = x * 153 % BASE
        row[:] = 0
        i = rank[x] - 1
        while i:
            for j in range(6):
                row[j] += tree[i, j]
            i -= i & -i
        total = (total + row[5] + x * row[4]) % MOD
        for j in (4, 2):
            row[j] = row[j-2] % MOD
            row[j+1] = (row[j-1] + x * row[j]) % MOD
        row[0], row[1] = 1, x
        i = rank[x]
        while i <= size:
            for j in range(6):
                tree[i, j] = (tree[i, j] + row[j]) % MOD
            i += i & -i
    return total


if __name__ == "__main__":
    print(solve(10**6))
