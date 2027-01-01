from collections import Counter, defaultdict
from math import comb

MOD = 10**9 + 7


def catalog(w):
    groups = defaultdict(Counter)
    for a in range(1, w):
        for b in range(a, w - a):
            prev = None
            for k in range(1, w - a - b + 1):
                layer = []
                for i in range(a):
                    row = []
                    for j in range(b):
                        right = row[-1] if j else prev[i][-1] if prev else (-10000, -10000)
                        down = layer[-1][j] if i else prev[-1][j] if prev else (10000, 10000)
                        hi, lo = right[0] + 1, down[1] - 1
                        if hi <= lo:
                            lo = hi = max(hi, min(0, lo))
                        row.append((lo, hi))
                    layer.append(row)
                prev = layer
                if lo == hi:
                    groups[-1][lo] += 1
                    if a != b:
                        groups[-1][-lo] += 1
                else:
                    # At the starting square both options must be integers.
                    assert right[0] == right[1] and down[0] == down[1] and hi >= lo + 2
                    groups[hi-lo-2][lo+1] += 1
                    if a != b:
                        groups[hi-lo-2][1-hi] += 1
    return groups


def solve(m, w):
    groups = catalog(w)
    dp = [Counter() for _ in range(m + 1)]
    dp[0][0] = 1
    answer = 0
    for width in sorted(groups, reverse=True):
        for t in range(m - 1, -1, -1):
            curr = dp[t]
            for n in range(t + 1, m + 1):
                bonus = width if width >= 0 and n % 2 else 0
                nxt = defaultdict(int)
                for base, count in groups[width].items():
                    for x, ways in curr.items():
                        nxt[x + base + bonus] += ways * count
                curr = {x: ways % MOD for x, ways in nxt.items()}
                if width < 0:
                    if n == m:
                        # All remaining entries are integers. Resolve ties by t.
                        ways = sum(v for x, v in curr.items() if x + t % 2 > 0)
                        answer += ways * comb(m, t)
                else:
                    for x, ways in curr.items():
                        dp[n][x] = (dp[n][x] + ways * comb(n, t)) % MOD
    answer += sum(v for x, v in dp[m].items() if x + m % 2 > 0)
    return answer % MOD


if __name__ == "__main__":
    print(solve(8, 64))
