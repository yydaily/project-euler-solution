import numpy as np
from numba import njit


@njit
def solve(n):
    mod = 1_000_000_007
    mean = 2*(n-1)
    dp = np.zeros((n+1, n*mean+1), dtype=np.int32)
    dp[0, 0] = 1
    for v in range(2*mean+1):
        for k in range(1, n+1):
            low = max(2*k*(k-1), v+2*(k-1)*(k-2))
            high = min(k*v, k*mean, v+(k-1)*mean, n*mean-(n-k)*v)
            for s in range(low, high+1):
                count = dp[k, s]+dp[k-1, s-v]
                dp[k, s] = count-mod if count >= mod else count
    return dp[n, n*mean]


if __name__ == "__main__":
    print(solve(100))
