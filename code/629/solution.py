MOD = 10**9+7


def grundy(n, k):
    g = [0]*(n+1)
    pairs = [set() for _ in range(n+1)]
    for size in range(2, n+1):
        for a in range(1, size):
            pairs[size].add(g[a] ^ g[size-a])
        reachable = pairs[size].copy()
        if k >= 3:
            for a in range(1, size):
                reachable.update(g[a] ^ v for v in pairs[size-a])
        if k >= 4:
            for a in range(2, size-1):
                for x in pairs[a]:
                    reachable.update(x ^ y for y in pairs[size-a])
        while g[size] in reachable:
            g[size] += 1
    return g


def wins(g):
    n = len(g)-1
    width = 1 << max(g).bit_length()
    dp = [[0]*width for _ in range(n+1)]
    dp[0][0] = 1
    for size in range(1, n+1):
        v = g[size]
        for total in range(size, n+1):
            row, prev = dp[total], dp[total-size]
            for x in range(width):
                row[x] = (row[x]+prev[x ^ v]) % MOD
    return sum(dp[n][1:]) % MOD


def solve(n):
    answer = 0
    for k in range(2, min(n, 4)+1):
        g = grundy(n, k)
        if k == 4:
            assert all(g[i] == i-1 for i in range(1, n+1))
        answer += wins(g)*(n-3 if k == 4 else 1)
    return answer % MOD


if __name__ == "__main__":
    print(solve(200))
