MOD = 999999937


def choose(n, k):
    # Lucas: one small binomial coefficient per base-MOD digit.
    top = bottom = 1
    while k:
        n, a = divmod(n, MOD)
        k, b = divmod(k, MOD)
        if b > a:
            return 0
        for j in range(1, min(b, a-b)+1):
            top = top*(a-j+1) % MOD
            bottom = bottom*j % MOD
    return top*pow(bottom, -1, MOD) % MOD


def coefficient(n, m, d):
    return choose(n, d)*choose(n-d-1, m-d-1) % MOD


if __name__ == "__main__":
    print(coefficient(10**13, 10**12, 10**4))
