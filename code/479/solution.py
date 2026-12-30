MOD = 1_000_000_007


def solve(n):
    numerator, denominator = 0, 1
    for k in range(2, n+1):
        square = k*k % MOD
        a = (1-square) % MOD
        term = a*(1-pow(a, n, MOD)) % MOD
        # Add term / square using a running common denominator.
        numerator = (numerator*square + denominator*term) % MOD
        denominator = denominator*square % MOD
    return numerator * pow(denominator, -1, MOD) % MOD


if __name__ == "__main__":
    print(solve(10**6))
