import numpy as np
from numba import njit

MOD = 10**9+7


@njit
def solve(n):
    need = np.zeros(n+1, dtype=np.int64)
    smooth = np.ones(n+1, dtype=np.int64)
    composite = np.zeros(n+1, dtype=np.bool_)
    large = []
    positions = np.zeros(n+1, dtype=np.int64)
    strides = [1]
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
                positions[j] += size
            for i in range(start, start+size):
                masks.append(masks[i] | bit)
                weights.append(weights[i]*p % MOD)
                weights[i] = weights[i]*(1-p) % MOD
            start += size
            bit *= 2
        strides.append(len(masks))

    two = np.ones(n+1, dtype=np.int64)
    for i in range(1, n+1):
        two[i] = two[i-1]*2 % MOD
    # Prefix sums over exponent vectors give the smooth counts.
    counts = np.zeros(len(masks), dtype=np.int64)
    for i in range(1, n+1):
        counts[positions[i]] += smooth[i]
    for j in range(1, len(strides)):
        step, block = strides[j-1], strides[j]
        for base in range(0, len(masks), block):
            for i in range(base+step, base+block):
                counts[i] += counts[i-step]

    limit = n//large[0] if len(large) else 0
    factors = np.ones((limit+1, limit+1), dtype=np.int64)
    for p in large:
        q = n//p
        for k in range(1, q+1):
            factor = (1+p*(two[k]-1)) % MOD
            factors[q, k] = factors[q, k]*factor % MOD

    total = 0
    for t in range(len(masks)):
        value = weights[t]*two[counts[t]] % MOD
        seen = 0
        for q in range(1, limit+1):
            if need[q] & ~masks[t] == 0:
                seen += 1
            value = value*factors[q, seen] % MOD
        total = (total+value) % MOD
    return total


if __name__ == "__main__":
    print(solve(800))
