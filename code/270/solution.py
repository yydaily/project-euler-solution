def solve(n):
    mod = 10**8
    points = ([(i, 0) for i in range(n)] + [(n, i) for i in range(n)] +
              [(n - i, n) for i in range(n)] + [(0, n - i) for i in range(n)])
    size = 4 * n
    dp = [[0] * size for _ in points]
    for i in range(size - 1):
        dp[i][i + 1] = 1
    for gap in range(2, size):
        for i in range(size - gap):
            j = i + gap
            x, y = points[i]
            u, v = points[j]
            for k in range(i + 1, j):
                a, b = points[k]
                if (a - x) * (v - y) != (b - y) * (u - x):
                    dp[i][j] += dp[i][k] * dp[k][j]
            dp[i][j] %= mod
    return dp[0][-1]


if __name__ == "__main__":
    print(solve(30))
