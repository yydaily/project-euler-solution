from math import gcd, isqrt
from array import array


def sieve(limit):
    # Only odd composites need a stored factor, at most sqrt(limit).
    factor = array("H", [0]) * (limit // 2 + 1)
    for p in range(3, isqrt(limit) + 1, 2):
        if not factor[p // 2]:
            start = p * p // 2
            factor[start::p] = array("H", [p]) * len(range(start, len(factor), p))
    return factor


def divisors(n, factor):
    values = [1]
    while n > 1:
        p = (factor[n // 2] or n) if n % 2 else 2
        size = len(values)
        while n % p == 0:
            n //= p
            for i in range(len(values) - size, len(values)):
                values.append(values[i] * p)
    return values


def solve(limit):
    factor = sieve(4 * limit * limit)
    total = 0
    for r in range(2, limit + 1, 2):
        square = r * r
        factors = [(a, square // a) for a in divisors(square, factor)]
        buckets = [None] * (2 * limit)
        for x in range(1, isqrt(3 * square) + 1):
            g = gcd(x, r)
            u, v = x // g, r // g
            t = u * u + v * v
            # Build chains for t, which usually has fewer divisors than r squared.
            used = []
            for b in divisors(t, factor):
                c = t // b
                key = -g * c % u
                buckets[key] = (b, c, buckets[key])
                used.append(key)
            for a, h in factors:
                item = buckets[a % u]
                while item:
                    b, c, item = item
                    d, e = a * b, h * c
                    if d <= e and d >= u * x - r * v and (e + r * v) % u == 0 and gcd(b, h) == 1:
                        total += 2 * (x + (d + e + 2 * r * v) // u)
            for key in used:
                buckets[key] = None
    return total


if __name__ == "__main__":
    print(solve(2000))
