MOD = 989898989


def solve(n):
    fact = [1]*(n+1)
    inv = [1]*(n+1)
    for i in range(1, n+1):
        fact[i] = fact[i-1]*i % MOD
    inv[n] = pow(fact[n], -1, MOD)
    for i in range(n, 0, -1):
        inv[i-1] = inv[i]*i % MOD
    choose = [fact[n]*inv[i]*inv[n-i] % MOD for i in range(n+1)]

    # Extract x^(4n) from (1+x^5)^n (1+x^3)^n.
    total = 0
    for i in range(4*n//5+1):
        j, r = divmod(4*n-5*i, 3)
        if r == 0 and j <= n:
            total += choose[i]*choose[j]
    return total % MOD


if __name__ == "__main__":
    print(solve(9898))
