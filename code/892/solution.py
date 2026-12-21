MOD = 1234567891


def solve(n):
    term = den = 1
    total = 0
    for m in range(1, n // 2 + 1):
        u = m + 1
        scale = u * u % MOD
        weight = (u + 4*m) * u if 2*m < n else scale
        total = (total * scale + term * weight) % MOD
        den = den * scale % MOD
        term = 4 * term * (2*m + 1)**2 % MOD
    return 2 * total * pow(den, -1, MOD) % MOD


if __name__ == "__main__":
    print(solve(10000000))
