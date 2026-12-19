import numpy as np
from numba import njit


@njit
def solve(n):
    root = int(n**0.5)
    low = np.zeros(root+1, dtype=np.int64)
    high = np.zeros(root+1, dtype=np.int64)
    primes = np.empty(root, dtype=np.int64)
    for i in range(1, root+1):
        low[i], high[i] = i-1, n//i-1
    count = 0
    # Sieve all distinct floor quotients together, largest first.
    for p in range(2, root+1):
        if low[p] == low[p-1]:
            continue
        for i in range(1, min(root, n//(p*p))+1):
            d = i*p
            high[i] -= (high[d] if d <= root else low[n//d])-count
        for j in range(root, p*p-1, -1):
            low[j] -= low[j//p]-count
        primes[count] = p
        count += 1

    total = 0
    for i in range(count):
        p = primes[i]
        cube = p**3
        if cube > n:
            break
        if cube <= n//p//cube:
            total += 1
        total += high[cube] if cube <= root else low[n//cube]
        if p <= n//cube:
            total -= 1
        for j in range(i+1, count):
            q = primes[j]
            d = p*q
            if q > n//d:
                break
            choices = high[d] if d <= root else low[n//d]
            total += choices-j-1
    return total


if __name__ == "__main__":
    print(solve(10**12))
