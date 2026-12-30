import numpy as np
from numba import njit

MOD = 10**9


@njit
def sums(n, targets=None):
    composite = np.zeros(n+1, np.bool_)
    dp = np.zeros(n+1, np.int64)
    dp[0] = 1
    for p in range(2, n+1):
        if composite[p]:
            continue
        for j in range(p*p, n+1, p):
            composite[j] = True
        # Keep the full-table API if no target indices were specified.
        end = n if targets is None else n-p
        for j in range(p, end+1):
            dp[j] = (dp[j] + p*dp[j-p]) % MOD
        if targets is not None:
            for j in targets:
                if j <= end or j < p:
                    break
                dp[j] = (dp[j] + p*dp[j-p]) % MOD
    return dp


if __name__ == "__main__":
    fib = [0, 1]
    for _ in range(2, 25):
        fib.append(fib[-1]+fib[-2])
    dp = sums(fib[24], np.array(fib[:1:-1], dtype=np.int64))
    print(f"{sum(dp[x] for x in fib[2:]) % MOD:09d}")
