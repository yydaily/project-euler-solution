MOD = 987898789


def journeys(n, k):
    limit = n+k
    fact = [1]*(limit+1)
    for i in range(1, limit+1):
        fact[i] = fact[i-1]*i % MOD
    inv = [1]*(limit+1)
    inv[-1] = pow(fact[-1], -1, MOD)
    for i in range(limit, 0, -1):
        inv[i-1] = inv[i]*i % MOD

    total = 0
    for end in range(n+1):
        left, arrivals, ways = 0, 1, 1
        for i in range(n):
            back = k+i-arrivals
            right = back + (i < end)
            a, b = left-(i > end), right-(i < end)
            if min(a, b) < 0:
                ways = 0
                break
            ways = ways*fact[a+b] % MOD * inv[a] % MOD * inv[b] % MOD
            left, arrivals = back, right
        total += ways
    return total % MOD


def solve():
    return sum(journeys(500, 10**s) for s in range(5)) % MOD


if __name__ == "__main__":
    print(solve())
