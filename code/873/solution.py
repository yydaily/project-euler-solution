MOD = 10**9 + 7


def solve(p, q, r):
    if r < 2:
        return 0
    n, left = p + q, r - 2
    term = den = 1
    total = 0
    for i in range(1, n + 1):
        term = term * (left + i) % MOD
        den = den * i % MOD
    for k in range(1, min(p, q) + 1):
        total = (total + 2 * term) % MOD
        if left < 2:
            break
        top = n + left
        scale = k * top * (top - 1) % MOD
        den = den * scale % MOD
        term = term * left * (left - 1) % MOD
        total = (total * scale + term * (n - 2*k)) % MOD
        if left < 4:
            break
        scale = k * (top - 2) * (top - 3) % MOD
        den = den * scale % MOD
        total = total * scale % MOD
        term = term * (p - k) * (q - k) * (left - 2) * (left - 3) % MOD
        left -= 4
    return total * pow(den, -1, MOD) % MOD


if __name__ == "__main__":
    print(solve(1000000, 10000000, 100000000))
