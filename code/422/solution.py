def fib(k, m):
    if not k:
        return 0, 1
    a, b = fib(k // 2, m)
    c = a * (2 * b - a) % m
    d = (a*a + b*b) % m
    return (d, (c+d) % m) if k % 2 else (c, d)


def solve(n):
    # For n = 1 (mod 6), n >= 7, the parameter is positive.
    mod = 10**9 + 7
    u, v = fib(n - 2, mod - 1)
    a = pow(3, v, mod)
    b = pow(2, 2*u + v, mod)
    x = (4*a*a + 3*b*b + a*b) * pow(12, -1, mod)
    y = 4*b*b - 3*a*a + a*b
    return (x + y) % mod


if __name__ == "__main__":
    print(solve(11**14))
