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
    dp = np.zeros(n+1, dtype=np.int64)
    dp[0] = 1
    for k in range(1, n+1):
        p = spf[k]
        if p:
            d[k] = k//p + p*d[k//p]
        # Increasing order permits repeated parts.
        for j in range(k, n+1):
            dp[j] = (dp[j] + d[k]*dp[j-k]) % mod
    return dp[1:].sum() % mod


if __name__ == "__main__":
    print(solve(50000))
