from collections import Counter
from math import comb, lcm

MOD = 10**9+7


def patterns():
    weights = (2, 2, 3, 3, 3, 4, 4, 4, 4)
    groups = []
    out = Counter()

    def visit(i, coefficient):
        if i == len(weights):
            out[tuple(sorted([1]+[s for s, _ in groups]))] += coefficient
            return
        w = weights[i]
        for j, (s, size) in enumerate(groups):
            groups[j] = s+w, size+1
            visit(i+1, -coefficient*size)
            groups[j] = s, size
        groups.append((w, 1))
        visit(i+1, coefficient)
        groups.pop()

    visit(0, 1)
    return out


def exponents(n):
    composite = bytearray(n+1)
    freq = Counter()
    for p in range(2, n+1):
        if composite[p]:
            continue
        if p*p <= n:
            composite[p*p::p] = bytes([1])*((n-p*p)//p+1)
        e, x = 0, n
        while x:
            x //= p
            e += x
        freq[e] += 1
    return freq


def solve(n):
    freq = exponents(n)
    total = 0
    for weights, coefficient in patterns().items():
        period = lcm(*weights)
        length = period*len(weights)
        dp = [1]+[0]*(length-1)
        for w in weights:
            for i in range(w, length):
                dp[i] = (dp[i]+dp[i-w]) % MOD
        # Newton coefficients for each residue modulo period.
        for start in range(period, length, period):
            for i in range(length-1, start-1, -1):
                dp[i] = (dp[i]-dp[i-period]) % MOD
        ways = coefficient
        for e, count in freq.items():
            t, r = divmod(e, period)
            value = sum(comb(t, j)*dp[r+j*period]
                        for j in range(min(t+1, len(weights))))
            ways = ways*pow(value, count, MOD) % MOD
        total += ways
    return total*pow(2*6*24, -1, MOD) % MOD


if __name__ == "__main__":
    print(solve(10**6))
