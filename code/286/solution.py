def probability(q):
    dp = [1.0] + [0.0] * 20
    for x in range(1, 51):
        miss = x / q
        for hits in range(min(x, 20), 0, -1):
            dp[hits] = dp[hits] * miss + dp[hits - 1] * (1 - miss)
        dp[0] *= miss
    return dp[20]


def solve():
    low, high = 50.0, 100.0
    for _ in range(55):
        mid = (low + high) / 2
        if probability(mid) > 0.02:
            low = mid
        else:
            high = mid
    return (low + high) / 2


if __name__ == "__main__":
    print(f"{solve():.10f}")
