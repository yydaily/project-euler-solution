import numpy as np
from numba import njit

MOD = 10**9+7


@njit
def solve(n):
    need = np.zeros(n+1, dtype=np.int64)
    smooth = np.ones(n+1, dtype=np.int64)
    composite = np.zeros(n+1, dtype=np.bool_)
    large = []
    masks = [0]
    weights = [1]
    bit = 1
    for p in range(2, n+1):
        if composite[p]:
            continue
        for j in range(p*p, n+1, p):
            composite[j] = True
        if p*p > n:
            large.append(p)
            for j in range(p, n+1, p):
                smooth[j] = 0
            continue
        size = len(masks)
        start = 0
        power = 1
        while power*p <= n:
            power *= p
            for j in range(power, n+1, power):
                need[j] |= bit
            for i in range(start, start+size):
                masks.append(masks[i] | bit)
                weights.append(weights[i]*p % MOD)
                weights[i] = weights[i]*(1-p) % MOD
            start += size
            bit *= 2

    two = np.ones(n+1, dtype=np.int64)
    for i in range(1, n+1):
        two[i] = two[i-1]*2 % MOD
    prefix = np.zeros(n+1, dtype=np.int64)
    total = 0
    for mask, weight in zip(masks, weights):
        for i in range(1, n+1):
            prefix[i] = prefix[i-1] + (smooth[i] if need[i] & ~mask == 0 else 0)
        value = weight*two[prefix[n]] % MOD
        for p in large:
            factor = (1+p*(two[prefix[n//p]]-1)) % MOD
            value = value*factor % MOD
        total = (total+value) % MOD
    return total


if __name__ == "__main__":
    print(solve(800))
