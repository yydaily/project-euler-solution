from functools import lru_cache
from math import comb

MOD = 10**9 + 7


@lru_cache(None)
def digits(t, c):
    if not t:
        return [1]
    old = digits(t-1, max(0, c-1))
    width = 10 if c else 9
    result = [0]*(len(old)+width-1)
    for i, x in enumerate(old):
        for j in range(width):
            result[i+j] = (result[i+j]+x) % MOD
    return result


def solve(n):
    @lru_cache(None)
    def count(a, b, carry, budget):
        if a < b:
            return count(b, a, -carry, budget)
        if not a:
            return int(carry == 0)
        t = a+b
        left = budget-t
        total = 0
        for i in range(min(a, left)+1):
            for j in range(min(b, left-i)+1):
                shift = carry + a-i - 9*b
                dist = digits(t, i+j)
                value = 0
                for r in range((-shift) % 10, len(dist), 10):
                    value += dist[r]*count(i, j, (r+shift)//10, left)
                total += comb(a, i)*comb(b, j)*value
        return total % MOD

    return sum(count(a, b, 0, n+1-a-b)
               for k in range(2, (n+1)//2+1)
               for a in range(1, k) for b in [k-a]) % MOD


if __name__ == "__main__":
    print(solve(50))
