MOD = 10**9


def solve(n, coins):
    count = [0]*5
    for i in range(9):
        count[i//2] += n//9 + (i < n % 9)
    dp = [1]+[0]*7
    for _ in range(2*coins):
        dp = [sum(c*dp[v ^ g] for g, c in enumerate(count)) % MOD
              for v in range(8)]
    return sum(dp[1:]) % MOD


if __name__ == "__main__":
    print(f"{solve(10000019, 100):09d}")
