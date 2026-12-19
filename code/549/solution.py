import numpy as np
from numba import njit


@njit
def solve(n):
    root = int(n**0.5)
    cost = np.zeros((root+1, 28), dtype=np.int32)
    for p in range(2, root+1):
        if cost[p, 1]:
            continue
        for i in range(p+p, root+1, p):
            cost[i, 1] = -1
        # At m = j*p, the valuation rises by 1+v_p(j).
        power, j, e = 1, 0, 0
        while power <= n//p:
            j += 1
            t = j
            while power <= n//p:
                power *= p
                e += 1
                cost[p, e] = j*p
                if t % p:
                    break
                t //= p

    total = 0
    block = 1 << 18
    for lo in range(2, n+1, block):
        hi = min(n+1, lo+block)
        remaining = np.arange(lo, hi, dtype=np.int32)
        need = np.zeros(hi-lo, dtype=np.int32)
        for p in range(2, root+1):
            if cost[p, 1] < 0:
                continue
            for i in range((-lo) % p, hi-lo, p):
                t, e = remaining[i]//p, 1
                while t % p == 0:
                    t //= p
                    e += 1
                remaining[i] = t
                need[i] = max(need[i], cost[p, e])
        for i in range(hi-lo):
            total += max(remaining[i], need[i])
    return total


if __name__ == "__main__":
    print(solve(10**8))
