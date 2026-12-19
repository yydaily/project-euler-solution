from math import factorial


def solve():
    # Temporarily distinguish the two copies of each digit.
    dp = [[0]*11 for _ in range(11)]
    dp[0][0] = 1
    for d in list(range(10))*2:
        for k in range(10, 0, -1):
            for r, count in enumerate(dp[k-1]):
                dp[k][(r+d) % 11] += count

    # Complementary selections have the same weight. One tenth start with 0.
    return dp[10][45 % 11]*factorial(10)**2*9//(10*2**10)


if __name__ == "__main__":
    print(solve())
