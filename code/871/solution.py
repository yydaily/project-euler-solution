import numpy as np
from numba import njit


@njit
def drifting(n):
    nxt = np.empty(n, np.int64)
    degree = np.zeros(n, np.int32)
    used = np.zeros(n, np.bool_)
    queue = np.empty(n, np.int64)
    for x in range(n):
        nxt[x] = (x**3 + x + 1) % n
        degree[nxt[x]] += 1
    head = tail = count = 0
    for x in range(n):
        if degree[x] == 0:
            queue[tail] = x
            tail += 1
    while head < tail:
        x = queue[head]
        head += 1
        y = nxt[x]
        if not used[x] and not used[y]:
            used[x] = used[y] = True
            count += 1
        degree[y] -= 1
        if degree[y] == 0:
            queue[tail] = y
            tail += 1

    # Traverse blocked cycles before wholly free cycles.
    for phase in range(2):
        for x in range(n):
            if not degree[x] or (phase == 0 and not used[x]):
                continue
            pending = False
            while degree[x]:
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
