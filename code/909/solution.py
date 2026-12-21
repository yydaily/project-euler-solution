MOD = 10**9


def f(x):
    return x * (x + 1) % MOD


def h(x):
    return f(f(x * f(x) % MOD))


def solve():
    return h(h(1))


if __name__ == "__main__":
    print(solve())
