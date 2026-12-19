from functools import lru_cache
from math import isqrt


@lru_cache(None)
def g(n):
    # Ordered triples abc <= n. Sort them and restore multiplicities.
    total = 0
    a = 1
    while a**3 <= n:
        q = n // a
        total += 1 + 3 * (q // a - a)
        for b in range(a+1, isqrt(q)+1):
            total += 3 + 6 * (q // b - b)
        a += 1
    return total - sum(g(n // (d*d)) for d in range(2, isqrt(n)+1))


@lru_cache(None)
def h(n):
    # Ordered triples coprime to 3, weighted by chi(a)*chi(b).
    total = 0
    a = 0
    while (a+1)**3 <= n:
        a += 1
        if a % 3 == 0:
            continue
        x = 1 if a % 3 == 1 else -1
        q = n // a
        for b in range(a, isqrt(q)+1):
            if b % 3 == 0:
                continue
            y = 1 if b % 3 == 1 else -1
            top = q // b
            count = top - top//3 - b + b//3
            signed = (top % 3 == 1) - (b % 3 == 1)
            if a == b:
                total += 1 + count + 2*x*signed
            else:
                total += 1 + 2*x*y + 2*(x*y*count + (x+y)*signed)
    return total - sum(h(n // (d*d)) for d in range(2, isqrt(n)+1) if d % 3)


@lru_cache(None)
def four(n):
    return 3*g(n) - g(n//2) - four(n//2) if n else 0


def two(n):
    return 2*g(n) - two(n//2) if n else 0


def twelve(n):
    return 2*four(n) - twelve(n//3) if n else 0


def restricted(n):
    if not n:
        return 0
    return four(n) - 2*four(n//3) + four(n//9) - restricted(n//3)


def solve(n):
    return two(n) + twelve(n) + four(n//3) + (restricted(n) - h(n)) // 2


if __name__ == "__main__":
    print(solve(10**9))
