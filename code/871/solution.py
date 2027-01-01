import numpy as np
from numba import njit


@njit
def drifting(n):
    nxt = np.empty(n, np.int32)
    degree = np.zeros(n, np.int32)
    used = np.zeros(n, np.bool_)
    for x in range(n):
        nxt[x] = (x**3 + x + 1) % n
        degree[nxt[x]] += 1
    count = 0
    for start in range(n):
        x = start
        while degree[x] == 0:
            degree[x] = -1
            y = nxt[x]
            if not used[x] and not used[y]:
                used[y] = True
                count += 1
            degree[y] -= 1
            x = y

    # Traverse blocked cycles before wholly free cycles.
    for phase in range(2):
        for x in range(n):
            if degree[x] <= 0 or (phase == 0 and not used[x]):
                continue
            pending = False
            while degree[x] > 0:
                degree[x] = 0
                if pending and not used[x]:
                    count += 1
                pending = not used[x] and not pending
                x = nxt[x]
    return count


def solve():
    return sum(drifting(n) for n in range(100001, 100101))


if __name__ == "__main__":
    print(solve())
