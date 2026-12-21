from math import comb

MOD = 1234567891


def solve(n, days):
    # Coefficient of y^length z^k in the generating function of a run.
    run = [[0] * (n+1) for _ in range(n+1)]
    for k in range(1, n+1):
        for j in range(k):
            length = k+j
            if length > n:
                break
            v = comb(k-1, j) * 2**(k-1-j)
            run[length][k] += v
            if length < n:
                run[length+1][k] += v
        run[k][k] -= k

    dp = [[0] * (n+1) for _ in range(n+1)]
    dp[0][0] = 1
    for i in range(1, n+1):
        row = dp[i-1].copy()
        for length in range(2, i+1):
            before = max(0, i-length-1)
            for k in range((length+1)//2, length+1):
                coeff = run[length][k] % MOD
                for j in range(before+1):
                    row[k+j] += coeff * dp[before][j]
        dp[i] = [v % MOD for v in row]
    return sum(comb(days//2, k) * v for k, v in enumerate(dp[n])) % MOD


if __name__ == "__main__":
    print(solve(123, 4567891))
