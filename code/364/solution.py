MOD = 100_000_007


def solve(n):
    # a first-phase seats, r second-phase seats, k = a+1-r.
    a = (n + 2) // 3
    r, k = n + 1 - 2 * a, 3 * a - n
    fact = 1
    for i in range(2, a):
        fact = fact * i % MOD
    weight = fact**3 * a * pow(2, r, MOD) % MOD
    denominator = 4 * (2 if k == 2 else 1)  # Initially 4*k!, with k <= 2.
    numerator = 0
    while True:
        numerator = (numerator + weight * (4 * a * k + r * (r - 1))) % MOD
        if r < 2:
            break
        # Rescale the entire partial sum to the next common denominator.
        growth = 4 * (k + 1) * (k + 2) * (k + 3) % MOD
        denominator = denominator * growth % MOD
        numerator = numerator * growth % MOD
        weight = weight * a * a * (a + 1) % MOD
        a, r, k = a + 1, r - 2, k + 3
    return numerator * pow(denominator, -1, MOD) % MOD


if __name__ == "__main__":
    print(solve(10**6))
