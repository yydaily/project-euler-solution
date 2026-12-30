"""Pack station coordinates into sortable 64-bit keys. Requires NumPy."""
from bisect import bisect_right

import numpy as np


def stations(n):
    # After this prefix both coordinates are on cycles.
    prefix = 0
    for p in (2, 3):
        m, e = n, 0
        while m % p == 0:
            m //= p
            e += 1
        prefix = max(prefix, e)
    start = (pow(2, prefix, n), pow(3, prefix, n))
    x, y = start
    keys = np.empty(n + prefix, dtype=np.int64)
    for i in range(prefix, len(keys)):
        keys[i] = x*n + y
        x, y = 2*x % n, 3*y % n
        if x == start[0] and y == start[1]:
            break
    for j in range(prefix):
        keys[j] = pow(2, j, n)*n + pow(3, j, n)
    return keys[:i+1]


def longest(n):
    if n == 1:
        return 1
    m = n
    while m % 3 == 0:
        m //= 3
    if m == 1:
        # For powers of three the whole horizontal cycle is optimal.
        length, x = 1, 2
        while x != 1:
            x = 2*x % n
            length += 1
        return length
    keys = stations(n)
    keys.sort()
    tails = []
    for i in range(0, len(keys), 100_000):
        for y in (keys[i:i+100_000] % n).tolist():
            at = bisect_right(tails, y)
            if at == len(tails):
                tails.append(y)
            else:
                tails[at] = y
    return len(tails)


if __name__ == "__main__":
    print(sum(longest(k**5) for k in range(1, 31)))
