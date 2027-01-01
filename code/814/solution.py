import numpy as np
from numba import njit

MOD = 998244353


@njit
def solve(n):
    answer = 0
    for start in (0, 1, 3):
        dp = np.zeros((n+3, 4), dtype=np.int64)
        dp[2, start] = 1
        for _ in range(2*n):
            # Row k represents k-2 pairs, with two zero rows for padding.
            for k in range(n+2, 1, -1):
                a, b, c, d = dp[k, 0], dp[k, 1], dp[k, 2], dp[k, 3]
                x, y, z, w = dp[k-1, 0], dp[k-1, 1], dp[k-1, 2], dp[k-1, 3]
                total = a+b+c+d
                dp[k, 0] = (3*a+b+c+x+3*(y+z+w)+dp[k-2, 3]) % MOD
                dp[k, 1] = (total+a+b+z+w) % MOD
                dp[k, 2] = (total+a+c+y+w) % MOD
                dp[k, 3] = total % MOD
        answer += 2*dp[n+2, 2] if start == 1 else dp[n+2, start]
    return answer % MOD


if __name__ == "__main__":
    print(solve(1000))
