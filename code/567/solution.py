import math


def harmonic(n):
    if n < 100:
        return math.fsum(1 / i for i in range(1, n + 1))
    x = 1 / n
    return math.log(n) + 0.57721566490153286 + x / 2 - x*x / 12 + x**4 / 120


def solve(m):
    # Sum of the two expectations at the right endpoint.
    end = 0.0
    for i in range(max(1, m - 63), m + 1):
        end = end / 2 + (2 - 2.0**(-i)) / i
    correction = sum(2.0**(-i) / i for i in range(1, min(m, 64) + 1))
    return 4 * harmonic(m) - 2 * correction - end


if __name__ == "__main__":
    print(f"{solve(123456789):.8f}")
