from bisect import bisect_right
from functools import lru_cache


def solve(n):
    fib = [1, 2]
    while fib[-1] <= n:
        fib.append(fib[-1] + fib[-2])

    @lru_cache(None)
    def count(x):
        if x <= 0:
            return int(x == 0)
        i = bisect_right(fib, x) - 1
        return (1 << i) + count(x - fib[i]) - count(fib[i+1] - 3 - x)

    return count(n)


if __name__ == "__main__":
    print(solve(10**13))
