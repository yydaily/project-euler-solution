import numpy as np
from numba import njit

MOD = 10**18


@njit
def solve(n):
    remaining = np.empty(n+1, np.int64)
    largest = np.zeros(n+1, np.int32)
    for i in range(1, n+1):
        remaining[i] = 4*i*i+1

    total = 0
    for i in range(1, n+1):
        p = remaining[i]
        total = (total+max(p, largest[i])) % MOD
        # Both residues are beyond n if p > n+i.
        if p <= 1 or p > n+i:
            continue
        for start in (p-i, p+i):
            for j in range(start, n+1, p):
                largest[j] = max(largest[j], p)
                while remaining[j] % p == 0:
                    remaining[j] //= p
    return total


if __name__ == "__main__":
    print(f"{solve(10**7):018d}")
