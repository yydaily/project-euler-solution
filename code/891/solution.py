from itertools import permutations
from math import isqrt


def phi(n):
    v = n
    p = 2
    while p*p <= n:
        if n % p == 0:
            v -= v // p
            while n % p == 0:
                n //= p
        p += 1
    if n > 1:
        v -= v // n
    return v


def solve():
    denominators = set()
    for a, b, c in permutations((0, 11, 719)):
        x, y = b - a, c - a
        det = abs(719*x - 11*y)
        for d in range(1, isqrt(det) + 1):
            if det % d == 0:
                for q in (d, det // d):
                    if (x - 11) % q or (y - 719) % q:
                        denominators.add(q)
    return sum(map(phi, denominators))


if __name__ == "__main__":
    print(solve())
