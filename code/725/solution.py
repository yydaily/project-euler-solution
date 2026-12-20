from math import comb

MOD = 10**16


def solve(n):
    if n < 2:
        return 0
    column = sum(d * (2 * comb(n + d - 2, d) - (n - 1)) for d in range(1, 10))
    return column * ((10**min(16, n) - 1) // 9) % MOD


if __name__ == "__main__":
    print(solve(2020))
