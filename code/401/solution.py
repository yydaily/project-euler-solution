from math import isqrt


def squares(n):
    return n * (n + 1) * (2 * n + 1) // 6


def solve(n):
    m = isqrt(n)
    # Accumulate six times the exact sum, then divide once after the loop.
    scaled = -6 * m * squares(m)
    for i in range(1, m + 1):
        q = n // i
        scaled += q * (6 * i * i + (q + 1) * (2 * q + 1))
    return scaled // 6 % 10**9


if __name__ == "__main__":
    print(solve(10**15))
