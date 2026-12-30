MOD = 10**9+7


def grundy(n, k):
    if k == 2:
        return [0]+[(s-1) % 2 for s in range(1, n+1)]
    if k >= 4:
        return [0]+list(range(n))

    g = [0]*(n+1)
    for s in range(2, n+1):
        seen = [False]*s
        for a in range(1, s//2+1):
            seen[g[a] ^ g[s-a]] = True
            for b in range(a, (s-a)//2+1):
                seen[g[a] ^ g[b] ^ g[s-a-b]] = True
        g[s] = seen.index(False)
    return g


def wins(g):
    n = len(g)-1
    width = 1 << max(g).bit_length()
    dp = [[0]*width for _ in range(n+1)]
    dp[0][0] = 1
    active = 1
    for size in range(1, n+1):
        v = g[size]
        while active <= v:
            active *= 2
        for total in range(size, n+1):
            row, prev = dp[total], dp[total-size]
            for x in range(min(active, max(1, total-size))):
                row[x ^ v] = (row[x ^ v]+prev[x]) % MOD
    return sum(dp[n][1:]) % MOD


def solve(n):
    answer = 0
    for k in range(2, min(n, 4)+1):
        g = grundy(n, k)
        answer += wins(g)*(n-3 if k == 4 else 1)
    return answer % MOD


if __name__ == "__main__":
    print(solve(200))
