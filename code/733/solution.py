import numpy as np
from numba import njit

MOD = 1_000_000_007
BASE = 10_000_019


@njit
def solve(n):
    counts = np.zeros(1 << 16, dtype=np.uint8)
    for i in range(1, len(counts)):
        counts[i] = counts[i >> 1] + (i & 1)
    masks = np.zeros((BASE+15)//16, dtype=np.uint16)
    prefix = np.zeros(len(masks)+1, dtype=np.int32)
    x = 1
    for _ in range(n):
        x = x * 153 % BASE
        masks[x >> 4] |= 1 << (x & 15)
    for i in range(len(masks)):
        prefix[i+1] = prefix[i] + counts[masks[i]]
    size = prefix[-1]

    tree = np.zeros((size + 1, 6), dtype=np.int32)
    row = np.empty(6, dtype=np.int64)
    total = 0
    x = 1
    for _ in range(n):
        x = x * 153 % BASE
        block, lower = x >> 4, (1 << (x & 15)) - 1
        r = 1 + prefix[block] + counts[masks[block] & lower]
        row[:] = 0
        i = r - 1
        while i:
            for j in range(6):
                row[j] += tree[i, j]
            i -= i & -i
        total = (total + row[5] + x * row[4]) % MOD
        for j in (4, 2):
            row[j] = row[j-2] % MOD
            row[j+1] = (row[j-1] + x * row[j]) % MOD
        row[0], row[1] = 1, x
        i = r
        while i <= size:
            for j in range(6):
                v = tree[i, j] + row[j]
                tree[i, j] = v - MOD if v >= MOD else v
            i += i & -i
    return total


if __name__ == "__main__":
    print(solve(10**6))
