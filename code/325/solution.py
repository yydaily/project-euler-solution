from math import isqrt

MOD = 7**10
HALF = (MOD + 1) // 2


def triangle(n):
    return n * (n + 1) // 2 % MOD


def squares(n):
    return n * (n + 1) * (2*n + 1) // 6 % MOD


def moments(n):
    # Return sums of a_i, a_i^2 and i*a_i, where a_i = floor(i/phi).
    if n == 0:
        return 0, 0, 0
    m = (isqrt(5*n*n) - n) // 2
    a, b, c = moments(m)
    t, q = triangle(m), squares(m)
    return ((n*m - t - a) % MOD,
            (n*m*m - 2*q + t - 2*c + a) % MOD,
            (m*triangle(n) - (q + 2*c + b + t + a)*HALF) % MOD)


def solve(n):
    a, b, c = moments(n)
    all_pairs = (n - 1) * triangle(n)
    return (all_pairs - c - (a + b)*HALF) % MOD


if __name__ == "__main__":
    print(solve(10**16))
