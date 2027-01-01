MOD = 900497239
INV21 = 471689030


def solve(n):
    if n < 2:
        return 0
    x = pow(2, n // 2, MOD)
    # y = 2^n and z = 8^floor(n/2).
    square = x*x % MOD
    y, z = square*(1 + n%2) % MOD, square*x % MOD
    scaled = 7*(y*y % MOD - 1) - 42*(y-1) + 9*(z-1) + 21*(n%2)*z
    return scaled * INV21 % MOD


if __name__ == "__main__":
    print(solve(10000))
