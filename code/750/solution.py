import numpy as np
from numba import njit


@njit
def solve(n):
    pos = np.full(n + 1, -1, dtype=np.int32)
    value = 1
    for i in range(n):
        value = 3 * value % (n + 1)
        if value == 0 or pos[value] >= 0:
            raise ValueError("Card labels must be a permutation")
        pos[value] = i

    # Row i stores intervals [i, j] starting at index start[i].
    start = np.zeros(n + 1, dtype=np.int64)
    for i in range(2, n + 1):
        start[i] = start[i-1] + n - i + 2
    dp = np.zeros(n * (n+1) // 2, dtype=np.int32)
    tail = np.zeros(n, dtype=np.int32)
    for j in range(2, n + 1):
        for i in range(j - 1, 0, -1):
            tail[i] = dp[start[i+1] + j-i-1] + abs(pos[i] - pos[j])
            best = tail[i]
            for k in range(i + 1, j):
                best = min(best, dp[start[i] + k-i] + tail[k])
            dp[start[i] + j-i] = best
    return dp[n-1]


if __name__ == "__main__":
    print(solve(976))
