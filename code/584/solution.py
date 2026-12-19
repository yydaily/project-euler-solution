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
    weight = np.ones((group, cap+1))
    for t in range(1, group):
        for k in range(cap+1-t):
            weight[t, k] = weight[t-1, k]*(k+t)/(t*days)

    current = np.zeros((states, cap+1))
    nxt = np.zeros_like(current)
    total = 0.0
    for start in range(states):
        current.fill(0)
        current[start, 0] = 1
        for day in range(days):
            nxt.fill(0)
            for e in range(count):
                i, j, t = edges[e]
                for k in range(cap+1-t):
                    nxt[j, k+t] += current[i, k]*weight[t, k]
            current, nxt = nxt, current
        total += current[start].sum()
    return total


if __name__ == "__main__":
    print(f"{solve(365, 7, 4):.8f}")
