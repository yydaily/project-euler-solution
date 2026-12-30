import numpy as np
from numba import njit


@njit
def finish(x):
    if x <= 3:
        return 2 if x == 2 else 4
    # y and x-y have identical first squares modulo x.
    active = np.arange(2, x//2+1, dtype=np.int64)
    seen = np.zeros(x+x//4, dtype=np.int32)
    size, z = len(active), x
    while size > 1:
        if z > len(seen):
            seen = np.zeros(2*z, dtype=np.int32)
        count = 0
        for i in range(size):
            y = active[i]*active[i] % z
            if y > 1 and seen[y] != z:
                seen[y] = z
                active[count] = y
                count += 1
        size = count
        z += 1
    if size:
        y = active[0]
        while y > 1:
            y = y*y % z
            z += 1
    return z


def solve(n):
    best = 1
    pending = [(2, n, finish(n))]
    while pending:
        low, high, end = pending.pop()
        best = max(best, end-high+1)
        if end-low+1 <= best:
            continue
        mid = (low+high)//2
        pending.append((mid+1, high, end))
        pending.append((low, mid, finish(mid)))
    return best


if __name__ == "__main__":
    print(solve(3_000_000))
