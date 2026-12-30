import numpy as np
from numba import njit

MOD = 10**9


@njit
def initial(x):
    # Sum of cubes from 2 to x. Halve one factor before multiplying.
    if x % 2:
        triangle = (x % MOD) * ((x+1)//2 % MOD) % MOD
    else:
        triangle = (x//2 % MOD) * ((x+1) % MOD) % MOD
    return (triangle*triangle - 1) % MOD


@njit
def solve(limit):
    root = int(limit**0.5)
    low = np.zeros(root+1, np.int32)
    high = np.zeros(root+1, np.int32)
    for i in range(1, root+1):
        low[i] = initial(i)
        high[i] = initial(limit//i)

    # A high denominator can contain at most one already processed prime.
    active = np.arange(2, root+1, dtype=np.int32)
    size = len(active)
    used = np.zeros(root+1, np.bool_)
    for p in range(2, root+1):
        before = low[p-1]
        if low[p] == before:
            continue
        cube = p**3 % MOD
        keep, end = 0, limit//(p*p)
        for t in range(size):
            i = active[t]
            if i > end:
                break
            if i % p == 0:
                if used[i] or (i//p) % p == 0:
                    continue
                used[i] = True
            active[keep] = i
            keep += 1
            j = i*p
            value = high[j] if j <= root else low[limit//j]
            high[i] = (high[i] - cube*(value-before)) % MOD
        size = keep
        for x in range(root, p*p-1, -1):
            low[x] = (low[x] - cube*(low[x//p]-before)) % MOD

    total = 0
    for p in range(2, root+1):
        if low[p] != low[p-1]:
            total = (total + (p**3 % MOD)*(high[p]-low[p])) % MOD
    return total


if __name__ == "__main__":
    print(f"{solve(10**12):09d}")
