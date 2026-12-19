import numpy as np
from numba import njit

MOD = 10**9 + 7


@njit
def solve(n, k):
    sg = np.zeros(n//2, dtype=np.int32)
    index = 1  # prime 2
    for p in range(3, n, 2):
        if sg[p//2] == 0:
            index += 1
            for i in range(p//2, len(sg), p):
                if not sg[i]:
                    sg[i] = index
    size = 1
    while size <= index:
        size *= 2
    counts = np.zeros(size, dtype=np.int64)
    counts[0] = (n-1)//2
    sg[0] = 1
    for g in sg:
        counts[g] += 1

    step = 1
    while step < size:
        for i in range(0, size, 2*step):
            for j in range(i, i+step):
                x, y = counts[j], counts[j+step]
                counts[j], counts[j+step] = x+y, x-y
        step *= 2
    total = 0
    for x in counts:
        e, power = k, 1
        while e:
            if e & 1:
                power = power*x % MOD
            x = x*x % MOD
            e >>= 1
        total += power
    total %= MOD
    while size > 1:
        total = (total + total % 2 * MOD)//2
        size //= 2
    return total


if __name__ == "__main__":
    print(solve(10**7, 10**7))
