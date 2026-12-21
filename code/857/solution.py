from numba import njit


@njit
def solve(n):
    mod = 1_000_000_007
    four, five = 750000006, 700000005  # 18/4! and 12/5!
    a, b, c, d, e, factorial = 1, 0, 0, 0, 0, 1
    for i in range(1, n+1):
        a, b, c, d, e = (a+b+c+four*d+five*e) % mod, a, b, c, d
        factorial = factorial*i % mod
    return a*factorial % mod


if __name__ == "__main__":
    print(solve(10000000))
