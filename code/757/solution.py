from math import isqrt

import numpy as np


def last(q):
    return (isqrt(4*q + 1) - 1) // 2


def solve(limit):
    start = list(range(last(isqrt(limit)) + 1))
    total = 0
    edge = 0
    while edge * edge < limit:
        edge += 100_000
        high = min(edge * edge, limit)
        chunks = []
        for i in range(1, last(isqrt(high)) + 1):
            a = i * (i+1)
            stop = last(high // a) + 1
            if start[i] < stop:
                j = np.arange(start[i], stop, dtype=np.int64)
                chunks.append(a * j * (j+1))
                start[i] = stop
        if chunks:
            values = np.concatenate(chunks)
            values.sort()
            total += 1 + np.count_nonzero(values[1:] != values[:-1])
    return total


if __name__ == "__main__":
    print(solve(10**14))
