import numpy as np
from numba import njit


@njit
def solve(n):
    mod = 1_000_000_007
    mean = 2*(n-1)
    cap = n*n//2
    dp = np.zeros((n+1, cap+1), dtype=np.int32)
    dp[0, 0] = 1
    # Count the positive deficits on either side of the mean.
    for gap in range(mean, 0, -1):
        for k in range(1, n-(gap+1)//2+1):
            high = min(2*k*(n-k), gap+2*(k-1)*(n-k+1))
            for d in range(k*gap, high+1):
                count = dp[k, d]+dp[k-1, d-gap]
                dp[k, d] = count-mod if count >= mod else count

    answer = 0
    for d in range(cap+1):
        prefix = 0
        for k in range(n+1):
            prefix = (prefix+dp[k, d]) % mod
            answer = (answer+prefix*dp[n-k, d]) % mod
    return answer


if __name__ == "__main__":
    print(solve(100))
