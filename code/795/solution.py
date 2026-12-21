import numpy as np
from numba import njit


@njit
def solve(n):
    limit = n//2
    phi = np.arange(limit+1, dtype=np.int32)
    root = np.ones(limit+1, dtype=np.int32)
    for p in range(2, limit+1):
        if phi[p] == p:
            for i in range(p, limit+1, p):
                phi[i] -= phi[i]//p
    for k in range(2, int(n**0.5)+1):
        step = k*k//(2 if k%2 == 0 else 1)
        for i in range(step, limit+1, step):
            root[i] = k
    odd = (n+1)//2
    total = -odd*odd
    for i in range(1, limit+1):
        count = limit//i
        weight = phi[i]*(2 if i%2 == 0 else 1)
        total += weight*root[i]*(count*(count+1)//2)
    return total


if __name__ == "__main__":
    print(solve(12345678))
