from math import gcd

import numpy as np
from numba import njit


@njit
def identity(e, m):
    x, y = 1, 0
    a, b = 1, 1
    while e:
        if e & 1:
            x, y = (x*a + 7*y*b) % m, (x*b + y*a) % m
        a, b = (a*a + 7*b*b) % m, 2*a*b % m
        e //= 2
    return x == 1 and y == 0


@njit
def solve(n):
    factor = np.arange(n + 2, dtype=np.int32)
    for p in range(2, int((n+1)**0.5) + 1):
        if factor[p] == p:
            for j in range(p*p, n+2, p):
                factor[j] = p

    order = np.zeros(n + 1, dtype=np.int64)
    total = 0
    for x in range(5, n + 1, 2):
        if x % 3 == 0:
            continue
        p = int(factor[x])
        if p == x:
            e = 7 if p == 7 else p*p - 1
            if p != 7:
                for side in (p-1, p+1):
                    v = side
                    while v > 1:
                        q = factor[v]
                        while v % q == 0:
                            v //= q
                        while e % q == 0 and identity(e // q, p):
                            e //= q
        else:
            t = x
            while t % p == 0:
                t //= p
            if t == 1:
                e = order[x // p]
                if not identity(e, x):
                    e *= p
            else:
                a, b = order[t], order[x // t]
                e = a // gcd(a, b) * b
        order[x] = e
        total += e
    return total


if __name__ == "__main__":
    print(solve(10**6))
