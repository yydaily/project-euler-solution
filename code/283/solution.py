from math import gcd, isqrt
from array import array


def sieve(limit):
    factor = array("I", range(limit + 1))
    for p in range(2, isqrt(limit) + 1):
        if factor[p] == p:
            for i in range(p * p, limit + 1, p):
                factor[i] = p
    return factor


def divisors(n, factor):
    values = [1]
    while n > 1:
        p = factor[n]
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
            # Store one divisor pair for each residue, chaining collisions.
            for pair in factors:
                key = pair[0] % u
                buckets[key] = (pair, buckets[key])
            for b in divisors(t, factor):
                c = t // b
                item = buckets[-g * c % u]
                while item:
                    (a, h), item = item
                    d, e = a * b, h * c
                    if d <= e and d >= u * x - r * v and (e + r * v) % u == 0 and gcd(b, h) == 1:
                        total += 2 * (x + (d + e + 2 * r * v) // u)
            for a, h in factors:
                buckets[a % u] = None
    return total


if __name__ == "__main__":
    print(solve(2000))
