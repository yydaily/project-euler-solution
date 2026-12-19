import numpy as np
from numba import njit

MOD = 10**9


@njit
def sums(n):
    composite = np.zeros(n+1, np.bool_)
    dp = np.zeros(n+1, np.int64)
    dp[0] = 1
    for p in range(2, n+1):
        if composite[p]:
            continue
        for j in range(p*p, n+1, p):
            composite[j] = True
        for j in range(p, n+1):
            dp[j] = (dp[j] + p*dp[j-p]) % MOD
    return dp


if __name__ == "__main__":
    fib = [0, 1]
    for _ in range(2, 25):
        fib.append(fib[-1]+fib[-2])
    dp = sums(fib[24])
    print(f"{sum(dp[x] for x in fib[2:]) % MOD:09d}")
