import math


def harmonic(n):
    if n < 100:
        return math.fsum(1 / i for i in range(1, n + 1))
    x = 1 / n
    return math.log(n) + 0.57721566490153286 + x / 2 - x*x / 12 + x**4 / 120


def leading(n):
    if n <= 12:
        num, den = 0, 1
        for i in range(1, n + 1):
            num, den = num * i + den, den * i
        den <<= n
        while num < 10**6 * den:
            num *= 10
        return num // den
    # Keep only the fractional part of n log10(2).
    part = n * 301029995 % 10**9 / 10**9 + n * 6.639811952137389e-10
    exponent = math.log10(harmonic(n)) - part
    return int(10**(6 + exponent - math.floor(exponent)))


if __name__ == "__main__":
    print(leading(123456789))
