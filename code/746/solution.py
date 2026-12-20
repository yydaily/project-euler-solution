MOD = 1_000_000_007


def solve(limit):
    size = 4 * limit
    fact = [1] * (size + 1)
    for i in range(1, size + 1):
        fact[i] = fact[i-1] * i % MOD
    inv = [1] * (size + 1)
    inv[size] = pow(fact[size], -1, MOD)
    for i in range(size, 0, -1):
        inv[i-1] = inv[i] * i % MOD

    a, b = [], []
    power = 1
    for j in range(limit + 1):
        a.append(power * inv[j] % MOD)
        b.append(fact[2*j]**2 * inv[4*j] * inv[j] % MOD)
        power = -4 * power % MOD

    total = 0
    for n in range(2, limit + 1):
        row = sum(a[n-j] * b[j] * fact[n+3*j-1] for j in range(n+1))
        total = (total + 8*n*fact[n]*row) % MOD
    return total


if __name__ == "__main__":
    print(solve(2021))
