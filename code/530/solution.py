import numpy as np
from numba import njit


@njit
def pairs(x):
    root = int(x**0.5)
    total = 0
    for i in range(1, root+1):
        total += x//i
    return 2*total - root*root


@njit
def solve(n):
    root = int(n**0.5)
    phi = np.arange(root+1, dtype=np.int32)
    for p in range(2, root+1):
        if phi[p] == p:
            for j in range(p, root+1, p):
                phi[j] -= phi[j]//p

    total = last = count = 0
    for d in range(1, root+1):
        x = n//(d*d)
        if x != last:
            last, count = x, pairs(x)
        total += phi[d]*count
    return total


if __name__ == "__main__":
    print(solve(10**15))
