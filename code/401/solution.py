from math import isqrt


def squares(n):
    return n * (n + 1) * (2 * n + 1) // 6


def solve(n):
    m = isqrt(n)
    total = -m * squares(m)
    for i in range(1, m + 1):
        q = n // i
        total += i * i * q + squares(q)
    return total % 10**9


if __name__ == "__main__":
    print(solve(10**15))
