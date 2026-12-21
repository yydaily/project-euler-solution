from math import comb, factorial

MOD = 10**9 + 7


def solve(n):
    total = 0
    for k in range(1, n//2+1):
        edges = comb(n, k) * k**(k-1) * (n-k)**(n-k-1)
        if 2*k == n:
            edges //= 2
        total += k*edges
    return total * factorial(n-1) % MOD


if __name__ == "__main__":
    print(solve(100))
