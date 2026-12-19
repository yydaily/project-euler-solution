from bisect import bisect_right
import numpy as np


def solve(target, bound):
    sides = [1]
    for p in (2, 3, 5, 7, 11, 13, 17, 19, 23):
        for a in sides:
            if a*p <= 11*bound//10:
                sides.append(a*p)
    sides.sort()
    data = np.array(sides, dtype=np.int64)
    best = [0]*(target+1)
    hi = bound
    while hi:
        lo = hi*10//11
        # All variants of the same area belong to the same band.
        blocks = []
        for i in range(bisect_right(sides, 10*lo//11), bisect_right(sides, hi)):
            a = sides[i]
            start = max(i, bisect_right(sides, lo*lo//a))
            end = bisect_right(sides, min(11*a//10, hi*hi//a))
            if start < end:
                blocks.append(a*data[start:end])
        if blocks:
            areas, counts = np.unique(np.concatenate(blocks), return_counts=True)
            for k in range(2, target+1):
                hits = np.flatnonzero(counts == k)
                if len(hits):
                    best[k] = int(areas[hits[0]])
        hi = lo
    if not all(best[2:]):
        raise ValueError("increase bound")
    return sum(best[2:])


if __name__ == "__main__":
    print(solve(100, 50000000))
