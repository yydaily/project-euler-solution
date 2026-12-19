MOD = 1_307_674_368_000


def fib(n, m):
    if n == 0:
        return 0, 1
    a, b = fib(n // 2, m)
    c = a * (2*b - a) % m
    d = (a*a + b*b) % m
    return (d, (c+d) % m) if n % 2 else (c, d)


def polynomial(n, x):
    if x == 0:
        return 0
    divisor = x*x + x - 1
    m = MOD * divisor
    a, b = fib(n, m)
    numerator = (pow(x, n+1, m) * (a*x + b) - x) % m
    return numerator // divisor


if __name__ == "__main__":
    print(sum(polynomial(10**15, x) for x in range(101)) % MOD)
