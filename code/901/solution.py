from math import exp

import numpy as np
from numba import njit


@njit
def solve(scale):
    n = 36 * scale
    slope = np.empty(1024)
    cost = np.empty(1024)
    head = tail = 0
    slope[0], cost[0] = 1.0, 0.0
    for i in range(1, n + 1):
        x = i / scale
        while head < tail and cost[head+1] - cost[head] <= x * (slope[head] - slope[head+1]):
            head += 1
        value = cost[head] + x * slope[head]
        s = exp(-x)
        while head < tail:
            a = (value - cost[tail]) * (slope[tail-1] - slope[tail])
            b = (cost[tail] - cost[tail-1]) * (slope[tail] - s)
            if a > b:
                break
            tail -= 1
        if tail+1 == len(slope):
            if head >= len(slope)//2:
                slope[:tail+1-head] = slope[head:]
                cost[:tail+1-head] = cost[head:]
                tail -= head
                head = 0
            else:
                new_slope = np.empty(2*len(slope))
                new_cost = np.empty(2*len(cost))
                new_slope[:len(slope)] = slope
                new_cost[:len(cost)] = cost
                slope, cost = new_slope, new_cost
        tail += 1
        slope[tail], cost[tail] = s, value
    return cost[tail]


if __name__ == "__main__":
    print(f"{solve(100000):.9f}")
