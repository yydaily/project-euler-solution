import numpy as np
from numba import njit

MOD = 993353399


@njit
def solve(lo, hi):
    size, limit = hi-lo+1, int(np.sqrt(hi))
    skip = np.zeros(size, dtype=np.bool_)
    rest = np.arange(lo-1, hi, dtype=np.int64)
    f = np.ones(size, dtype=np.int64)
    root = int(np.sqrt(limit))
    block = max(32768, root)
    base = np.zeros(root+1, dtype=np.bool_)
    composite = np.empty(block, dtype=np.bool_)
    for p in range(2, int(np.sqrt(root))+1):
        if not base[p]:
            for j in range(p*p, root+1, p):
                base[j] = True
    for left in range(2, limit+1, block):
        right = min(limit, left+block-1)
        composite.fill(False)
        for q in range(2, int(np.sqrt(right))+1):
            if base[q]:
                continue
            first = max(q*q, (left+q-1)//q*q)
            for j in range(first, right+1, q):
                composite[j-left] = True
        for p in range(left, right+1):
            if composite[p-left]:
                continue
            offset = (-lo) % p
            for i in range(offset, size, p):
                if lo+i > p:
                    skip[i] = True
            for i in range((offset+1)%p, size, p):
                if skip[i] or rest[i] == 0:
                    continue
                phi, term = p-1, 1
                while rest[i] % p == 0:
                    rest[i] //= p
                    term = (term*p % MOD*p + phi) % MOD
                    phi = phi*p % MOD
                f[i] = f[i]*term % MOD
    total = 0
    for i in range(size):
        if skip[i] or lo+i < 2:
            continue
        m = (lo+i-1) % MOD
        if rest[i] > 1:
            q = rest[i] % MOD
            f[i] = f[i]*((q*q+q-1) % MOD) % MOD
        total = (total + m*(m+f[i])) % MOD
    return total


if __name__ == "__main__":
    print(solve(10000000000000000, 10000000001000000))
