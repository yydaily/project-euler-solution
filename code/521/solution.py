import numpy as np
from numba import njit

MOD = 10**9


@njit
def solve(n):
    root = int(n**0.5)
    count = np.empty(2*root+1, dtype=np.int64)
    sums = np.empty_like(count)
    for i in range(1, 2*root+1):
        x = i if i <= root else n//(i-root)
        count[i] = x-1
        y = x % (2*MOD)
        sums[i] = (y*(y+1)//2-1) % MOD

    active = np.arange(1, root+1, dtype=np.int64)
    size = root
    total = 0
    for p in range(2, root+1):
        if count[p] == count[p-1]:
            continue
        before = count[root+1]
        # Later queries only use denominators free of primes <= p.
        keep, end = 0, n//(p*p)
        for t in range(size):
            i = active[t]
            if i > end:
                break
            if i % p == 0:
                continue
            active[keep] = i
            keep += 1
            d = i*p
            j = root+d if d <= root else n//d
            count[root+i] -= count[j]-count[p-1]
            sums[root+i] = (sums[root+i]-p*(sums[j]-sums[p-1])) % MOD
        size = keep
        # The numbers just removed from [2,n] have least prime factor p.
        total += p*(before-count[root+1])
        for i in range(root, p*p-1, -1):
            count[i] -= count[i//p]-count[p-1]
            sums[i] = (sums[i]-p*(sums[i//p]-sums[p-1])) % MOD
    return (total+sums[root+1]) % MOD


if __name__ == "__main__":
    print(solve(10**12))
