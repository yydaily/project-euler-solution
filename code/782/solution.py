import numpy as np
from numba import njit


@njit
def solve(n):
    size = n*n
    cost = np.full(size//2 + 1, 4, dtype=np.uint8)
    for a in range(1, n+1):
        for b in range(a, n+1):
            k = a*b
            cost[min(k, size-k)] = 3
        for b in range(1, n-a):
            c = n-a-b
            for k in (a*a+b*b, a*a+b*b+c*c, a*b+b*c+c*a,
                      2*a*b, a*a+2*a*b, c*c+2*a*b, a*a+c*c+2*a*b):
                cost[min(k, size-k)] = 3
    for a in range(1, n):
        for k in (a*a, 2*a*(n-a)):
            cost[min(k, size-k)] = 2
    cost[0] = 1
    return 2*int(cost.sum()) - (cost[-1] if size % 2 == 0 else 0)


if __name__ == "__main__":
    print(solve(10000))
