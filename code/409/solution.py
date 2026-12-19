MOD = 1_000_000_007


def winning(n):
    q = pow(2, n, MOD)
    common = positive = signed = 1
    for i in range(2, n + 1, 2):
        common = common * (q - i) % MOD
        positive = positive * (q - i + 1) % MOD
        signed = signed * (1 - i) % MOD
    if n % 2:
        positive = positive * (q - n) % MOD
        signed = -signed * n % MOD
    factor = (q - 1) * pow(q, -1, MOD) % MOD
    return factor * common * (positive - signed) % MOD


if __name__ == "__main__":
    print(winning(10**7))
