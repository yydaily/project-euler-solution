from functools import lru_cache

MOD = 10**9+7


def solve(n, m):
    inf = m+1

    @lru_cache(None)
    def count(left, budget, a, b, need):
        if left < need:
            return 0
        if b == 0:
            return (left-need+1) % MOD
        total = int(need == 0)
        for i in range(min(b, budget, left-1)+1):
            upper = i if i >= a else (b-1 if b != inf else inf)
            total += count(left-1, budget-i, min(a, i), upper, max(i, need-1))
        return total % MOD

    return count(n, m, inf, inf, 0)


if __name__ == "__main__":
    print(solve(10**18, 40))
