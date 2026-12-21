from math import gcd

MOD = 10**9 + 7


def solve(m):
    n = m*(m+1) // 2
    pos = [0] * n
    fact = [1] * (n + 1)
    inv = [1] * (n + 1)
    for i in range(1, n + 1):
        pos[MOD*i % n] = i - 1
        fact[i] = fact[i-1] * i % MOD
        if i > 1:
            inv[i] = MOD - MOD // i * inv[MOD % i] % MOD
    cycles = [pos[a*(a-1)//2:a*(a+1)//2] for a in range(1, m+1)]
    total = fact[m]
    for a, left in enumerate(cycles, 1):
        for b, right in enumerate(cycles, 1):
            g = gcd(a, b)
            wins = [0] * g
            for i, x in enumerate(left):
                for j, y in enumerate(right):
                    if x > y:
                        wins[(i-j) % g] += 1
            subtotal = 0
            for i, x in enumerate(left):
                count = sum(wins[(i-j) % g] for j, y in enumerate(right) if x < y)
                subtotal += fact[n-x-1] * count
            total += subtotal % MOD * inv[a] * inv[b] * g * fact[m]
    return total % MOD


if __name__ == "__main__":
    print(solve(100))
