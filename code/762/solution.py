from itertools import product

MOD = 10**9


def solve(n):
    states = [s for s in product(range(4), repeat=4) if sum(s) < 4]
    edges = [[] for _ in states]
    for i, s in enumerate(states):
        for j, t in enumerate(states):
            if all(s[k] + s[k-1] - t[k] in (0, 1) for k in range(4)):
                edges[i].append((j, sum(t)))

    dp = [[0]*len(states) for _ in range(4)]
    for step in range(n):
        row = dp[step % 4]
        for i, out in enumerate(edges):
            total = 0
            for j, cost in out:
                if cost == 0:
                    total += step == 0
                elif step >= cost:
                    total += dp[(step-cost) % 4][j]
            row[i] = total % MOD
    return row[states.index((1, 0, 0, 0))]


if __name__ == "__main__":
    print(f"{solve(100000):09d}")
