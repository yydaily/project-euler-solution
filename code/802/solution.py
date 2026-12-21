import numpy as np
from numba import njit

MOD = 1020340567


@njit
def solve(n):
    sums = np.zeros(n+1, dtype=np.int32)
    power = 1
    for i in range(1, n+1):
        sums[i] = 2 if i == 1 else power
        power = power*2 % MOD
    total = 0
    for d in range(1, n+1):
        total = (total+sums[d]) % MOD
        for j in range(2*d, n+1, d):
            v = sums[j]-sums[d]
            sums[j] = v+MOD if v < 0 else v
    return total


if __name__ == "__main__":
    print(solve(10000000))
