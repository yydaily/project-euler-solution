import numpy as np
from numba import njit


@njit
def inverse(a, n):
    x, y, b = 1, 0, n
    while b:
        q = a//b
        a, b = b, a-q*b
        x, y = y, x-q*y
    return x % n


@njit
def mobius(x):
    sign, p = 1, 5
    # x divides a number of the form m^2+1 and is odd.
    while p*p <= x:
        if x % p == 0:
            x //= p
            if x % p == 0:
                return 0
            sign = -sign
        p += 4
    return -sign if x > 1 else sign


@njit
def count(n, cut):
    bound = (n//cut+1)**2
    size = max(cut, bound)
    # Odd numbers only. 2 means unvisited, -2 means a prime factor 3 mod 4.
    mu = np.full((size+1)//2, 2, dtype=np.int8)
    mu[0] = 1
    for p in range(3, size+1, 2):
        if mu[p//2] != 2:
            continue
        if p % 4 == 3:
            for i in range(p//2, len(mu), p):
                mu[i] = -2
        else:
            for i in range(p//2, len(mu), p):
                if mu[i] != -2:
                    mu[i] = -1 if mu[i] == 2 else -mu[i]
            for i in range(p*p//2, len(mu), p*p):
                if mu[i] != -2:
                    mu[i] = 0

    total = n
    u = 2
    while u*u < cut:
        for v in range(1+u%2, u, 2):
            d = u*u+v*v
            if d > cut:
                break
            if mu[d//2] == 0 or mu[d//2] == -2:
                continue
            r = v*inverse(u, d) % d
            h = (r*r+1)//d*r % d
            root = r+d*((h+(h % 2)*d)//2)
            q, rem = divmod(n, d*d)
            total += mu[d//2]*(2*q + int(root <= rem) + int(d*d-root <= rem))
        u += 1

    for m in range(2, bound+1):
        if m % 4 == 0 or mu[m//2 if m % 2 else m//4] == -2:
            continue
        s = int(m**0.5)
        if s*s == m:
            continue
        a, b, c = s, 0, 1
        x0, x, y0, y = 1, s, 0, 1
        negative = True
        while x <= n:
            b = c*a-b
            c = (m-b*b)//c
            if c == 1 and negative and y > cut:
                total += mobius(y)
            a = (s+b)//c
            x0, x = x, a*x+x0
            y0, y = y, a*y+y0
            negative = not negative
    return total


def solve(n):
    return count(n, max(1, round(n**(2/3))))


if __name__ == "__main__":
    print(solve(123567101113))
