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
    cycles = [sorted((pos[a*(a-1)//2+i], i) for i in range(a))
              for a in range(1, m+1)]
    total = fact[m]
    for a, left in enumerate(cycles, 1):
        for b, right in enumerate(cycles, 1):
            g = gcd(a, b)
            seen = [0]*g
            wins = [0]*g
            weights = [0]*g
            j = 0
            for x, i in left:
                # Count strictly smaller labels in each right index class.
                while j < b and right[j][0] < x:
                    seen[right[j][1] % g] += 1
                    j += 1
                weight = fact[n-x-1]
                for r, less in enumerate(seen):
                    d = (i-r) % g
                    if a == b and d == 0:
                        continue
                    wins[d] += less
                    weights[d] += (b//g-less)*weight
            subtotal = sum(x*y for x, y in zip(wins, weights))
            total += subtotal % MOD * inv[a] * inv[b] * g * fact[m]
    return total % MOD


if __name__ == "__main__":
    print(solve(100))
