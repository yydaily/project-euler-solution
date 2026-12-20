from math import isqrt


def solve(n):
    trolls = []
    state = 1
    height = 0
    for _ in range(n):
        h = state % 101 + 50
        state = state * 5 % 1_000_000_007
        arm = state % 101 + 50
        state = state * 5 % 1_000_000_007
        iq = state % 101 + 50
        state = state * 5 % 1_000_000_007
        trolls.append((h + arm, h, iq))
        height += h
    slack = height - isqrt(height * height // 2) - 1
    dp = [0] * (slack + 301)
    for reach, h, iq in sorted(trolls):
        for t in range(slack + reach, h - 1, -1):
            dp[t] = max(dp[t], dp[t - h] + iq)
    return max(dp)


if __name__ == "__main__":
    print(solve(1000))
