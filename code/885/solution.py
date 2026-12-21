MOD = 1123455689


def solve(n):
    count = pow(10, n, 9 * MOD)
    total = 0
    for d in range(1, 10):
        weighted = pow(100 - 9*d, n, 9 * MOD)
        total += (weighted - count) // 9
    return total % MOD


if __name__ == "__main__":
    print(solve(18))
