MOD = 100_000_007


def solve(n):
    m = (n + 1) // 2
    fact = [1] * (m + 1)
    inv = [1] * (m + 1)
    for i in range(1, m + 1):
        fact[i] = fact[i-1] * i % MOD
    inv[m] = pow(fact[m], -1, MOD)
    for i in range(m, 0, -1):
        inv[i-1] = inv[i] * i % MOD

    total = 0
    for edges in range(3):
        # n = 2*a - 1 + doubles + edges. Increasing a removes two double gaps.
        start = (n + 4 - edges) // 3
        power = pow(2, n + 1 - edges - 2*start, MOD)
        for a in range(start, (n + 1 - edges)//2 + 1):
            doubles = n + 1 - edges - 2*a
            layouts = fact[a-1] * inv[doubles] * inv[a-1-doubles] % MOD
            orders = fact[a] * fact[doubles+edges] * fact[a-1] % MOD
            total += (2 if edges == 1 else 1) * layouts * orders * power
            power = power * ((MOD + 1)//4) % MOD
    return total % MOD


if __name__ == "__main__":
    print(solve(10**6))
