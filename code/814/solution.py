import numpy as np
from numba import njit

MOD = 998244353


@njit
def solve(n):
    answer = 0
    for start in range(4):
        dp = np.zeros((4, n+1), dtype=np.int32)
        nxt = np.empty_like(dp)
        dp[start, 0] = 1
        for _ in range(2*n):
            nxt.fill(0)
            for mask in range(4):
                for left in range(4):
                    for right in range(4):
                        if left & right:
                            continue
                        match = mask & left
                        gain = (match & 1) + (match >> 1) + (left == right == 0)
                        for k in range(gain, n+1):
                            s = nxt[right, k] + dp[mask, k-gain]
                            nxt[right, k] = s-MOD if s >= MOD else s
            dp, nxt = nxt, dp
        end = (start >> 1) | ((start & 1) << 1)
        answer = (answer + dp[end, n]) % MOD
    return answer


if __name__ == "__main__":
    print(solve(1000))
