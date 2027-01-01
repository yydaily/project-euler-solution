import numpy as np
from numba import njit


@njit
def solve(n):
    mod = 999676999
    spf = np.zeros(n+1, dtype=np.int32)
    for p in range(2, int(n**0.5)+1):
        if spf[p] == 0:
            for j in range(p*p, n+1, p):
                if spf[j] == 0:
                    spf[j] = p
    d = np.ones(n+1, dtype=np.int64)
    prefix = np.ones(n, dtype=np.int64)
    total = 0
    for k in range(1, n+1):
        p = spf[k]
        if p:
            d[k] = k//p + p*d[k//p]
        # Remove one largest part k. Only prefix sums through n-k are needed.
        for j in range(k, n-k+1):
            prefix[j] = (prefix[j] + d[k]*prefix[j-k]) % mod
        total += d[k]*prefix[n-k] % mod
    return total % mod


if __name__ == "__main__":
    print(solve(50000))
