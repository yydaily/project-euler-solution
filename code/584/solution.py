import numpy as np
from numba import njit


@njit
def solve(days, gap, group):
    # Each base-group digit is a day's occupancy.
    size = group**gap
    used = np.zeros(size, np.int32)
    index = np.full(size, -1, np.int32)
    states = 0
    for s in range(size):
        used[s] = used[s//group] + s%group
        if used[s] < group:
            index[s] = states
            states += 1

    edges = np.empty((states*group, 3), np.int32)
    count = 0
    for s in range(size):
        for t in range(group-used[s]):
            edges[count, 0] = index[s]
            edges[count, 1] = index[(s*group+t) % size]
            edges[count, 2] = t
            count += 1

    cap = days*(group-1)//(gap+1)
    weight = np.ones((group, cap))
    for t in range(1, group):
        for k in range(cap-t):
            weight[t, k] = weight[t-1, k]*(k+t)/(t*days)

    current = np.zeros((states, cap))
    nxt = np.zeros_like(current)
    # Fix the first person's birthday on day one. Count only the others.
    total = 1.0
    for s in range(size):
        if used[s] >= group-1:
            continue
        start = index[s]
        current.fill(0)
        for t in range(1, min(group-used[s], cap+1)):
            j = index[(s*group+t) % size]
            current[j, t-1] = weight[t-1, 0]
        for day in range(1, days):
            limit = min(cap, (day//(gap+1)+1)*(group-1))
            nxt.fill(0)
            for e in range(count):
                i, j, t = edges[e]
                for k in range(limit-t):
                    nxt[j, k+t] += current[i, k]*weight[t, k]
            current, nxt = nxt, current
        total += current[start].sum()
    return total


if __name__ == "__main__":
    print(f"{solve(365, 7, 4):.8f}")
