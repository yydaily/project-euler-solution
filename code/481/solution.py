def solve(skill):
    n = len(skill)
    # Each row contains all win probabilities, followed by the expected duration.
    dp = [None]*(1 << n)
    for mask in range(1, 1 << n):
        players = [i for i in range(n) if mask >> i & 1]
        m = len(players)
        rows = dp[mask] = [None]*n
        if m == 1:
            i = players[0]
            rows[i] = [0.0]*(n+1)
            rows[i][i] = 1.0
            continue

        miss = 1.0
        first = [0.0]*(n+1)
        for j, i in enumerate(players):
            best = None
            for d in range(1, m):
                out = players[(j+d) % m]
                turn = players[(j+1+(d == 1)) % m]
                candidate = dp[mask ^ (1 << out)][turn]
                if best is None or candidate[i] > best[i]:
                    best = candidate
            rows[i] = [skill[i]*x for x in best]
            rows[i][n] += 1
            for k in range(n+1):
                first[k] += miss*rows[i][k]
            miss *= 1-skill[i]

        # A full cycle of failures returns to the first player.
        rows[players[0]] = [x/(1-miss) for x in first]
        for j in range(m-1, 0, -1):
            i = players[j]
            nxt = rows[players[(j+1) % m]]
            for k in range(n+1):
                rows[i][k] += (1-skill[i])*nxt[k]
    return dp[-1][0]


if __name__ == "__main__":
    fib = [1, 1]
    while len(fib) <= 14:
        fib.append(sum(fib[-2:]))
    print(f"{solve([x/fib[-1] for x in fib[:-1]])[-1]:.8f}")
