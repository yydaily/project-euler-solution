MOD = 10**9


def f(x):
    return x * (x + 1) % MOD


def solve():
    x = 42
    return f(f(pow(f(x), x, MOD)))


if __name__ == "__main__":
    print(solve())
