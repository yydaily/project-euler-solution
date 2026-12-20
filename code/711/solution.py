MOD = 1_000_000_007


def solve(n):
    k = n // 2
    a = pow(2, k, MOD)
    b, c = a * a % MOD, pow(8, k, MOD)
    regular = (c - a) * pow(6, -1, MOD) + b - a
    special = 2 * (b - 1) * pow(3, -1, MOD) - k
    return (regular + special + (regular + c if n % 2 else b)) % MOD


if __name__ == "__main__":
    print(solve(12_345_678))
