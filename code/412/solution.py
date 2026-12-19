MOD = 76_543_217


def hooks(rows, cols, shift):
    result = 1
    for d in range(1, rows + cols):
        count = min(rows, cols, d, rows + cols - d)
        result = result * pow(d + shift, count, MOD) % MOD
    return result


def solve(m, n):
    side = m - n
    denominator = hooks(side, side, 2*n) * hooks(side, n, 0)**2 % MOD
    cells = m*m - n*n
    numerator = 1
    if cells < MOD // 2:
        for i in range(2, cells + 1):
            numerator = numerator * i % MOD
    else:
        numerator = MOD - 1
        for i in range(cells + 1, MOD):
            denominator = denominator * i % MOD
    return numerator * pow(denominator, -1, MOD) % MOD


if __name__ == "__main__":
    print(solve(10000, 5000))
