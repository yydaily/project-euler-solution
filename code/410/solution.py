from functools import lru_cache
from math import isqrt


def mobius(limit):
    mu = [1] * (limit + 1)
    prime = bytearray([1]) * (limit + 1)
    for p in range(2, limit + 1):
        if prime[p]:
            for j in range(p, limit + 1, p):
                prime[j] = 0
                mu[j] *= -1
            for j in range(p*p, limit + 1, p*p):
                mu[j] = 0
    return mu


@lru_cache(None)
def divisors(n):
    root = isqrt(n)
    return 2 * sum(n // i for i in range(1, root + 1)) - root**2


def count(r, x):
    limit = min(r, x)
    mu = mobius(isqrt(limit))
    total = 0
    for s in range(1, len(mu)):
        if not mu[s]:
            continue
        a, b = r // (s*s), x // (s*s)
        left = 1
        previous = previous_odd = 0
        while left <= min(a, b):
            u, v = a // left, b // left
            end = min(a // u, b // v)
            full = divisors(end)
            odd = 0
            if s % 2:
                odd = full - 2 * divisors(end // 2) + divisors(end // 4)
            # Twice the number of pairs of equal parity is uv + (uv mod 2).
            pairs = u * v
            total += mu[s] * ((full - previous) * (pairs + pairs % 2)
                              + (odd - previous_odd) * (pairs - pairs % 2))
            left = end + 1
            previous, previous_odd = full, odd
    return total


if __name__ == "__main__":
    print(2 * count(10**8, 10**9))
