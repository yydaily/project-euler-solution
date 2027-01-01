import numpy as np
from numba import njit

MOD = 10**9 + 7
P, Q = 708158977, 408855776  # P**2 - 3*Q**2 = 1


@njit
def divisor_sum(n):
    r = int(np.sqrt(n))
    total = 0
    for i in range(1, r+1):
        total += n//i
    return 2*total - r*r


@njit
def floors(n, c):
    # Sum floor(P*c*i/Q) over 1 <= i <= n.
    n += 1
    a, b, m = P*c, 0, Q
    total = 0
    while True:
        total += (n*(n-1)//2)*(a//m) + n*(b//m)
        a %= m
        b %= m
        y = a*n + b
        if y < m:
            return total
        n, b = y//m, y%m
        a, m = m, a


@njit
def strips(m):
    limit = m*Q//P
    r = int(np.sqrt(limit))
    mu = np.zeros(r+2, dtype=np.int64)
    mu[1] = 1
    for i in range(1, r+1):
        for j in range(2*i, r+1, i):
            mu[j] -= mu[i]
    total = 0
    for h in range(1, r+1):
        if mu[h] == 0:
            continue
        for g in range(1, r//h+1):
            t = limit//((g*h)**2)
            a = 1
            while a*a <= t:
                c = g*h*h*a
                last = t//a
                count = 2*(last-a)+1
                weight = 2*(floors(last, c)-floors(a-1, c)) - P*c*a//Q
                total += mu[h]*(count*(m//g)-weight)
                a += 1
    return total


@njit
def correction(x):
    small = int(np.sqrt(x))
    cache = np.zeros(small+1, dtype=np.int64)
    for i in range(1, small+1):
        cache[i] = divisor_sum(i)
    blocked = np.zeros(small+1, dtype=np.int32)
    total = divisor_sum(x)
    v = 1
    while 3*v*v < x:
        # Mark all numbers sharing a prime with this row, using v as the stamp.
        w, d = v, 2
        while w > 1:
            if d*d > w:
                d = w
            if w % d == 0:
                for j in range(v+d, small+1, d):
                    blocked[j] = v
                while w % d == 0:
                    w //= d
            d += 1
        u = v+1
        while u*u+u*v+v*v <= x:
            if (u-v) % 3 and blocked[u] != v:
                k = x//(u*u+u*v+v*v)
                total += 2*(cache[k] if k <= small else divisor_sum(k))
            u += 1
        v += 1
    return total


@njit
def solve(n):
    m = n//2
    return (2*divisor_sum(m) + 4*(strips(m) % MOD - correction(n//4))) % MOD


if __name__ == "__main__":
    print(solve(10**9))
