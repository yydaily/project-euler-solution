import numpy as np

from numba import njit

MOD = 10**9


@njit
def solve(n):
    total = 0
    u = 1
    while 3*u**4 <= n:
        first = 1 - u % 2
        bad = np.zeros(u, dtype=np.bool_)
        t = u
        while t % 2 == 0:
            t //= 2
        p = 3
        while t > 1:
            if p*p > t:
                p = t
            if t % p == 0:
                for v in range(first*p, u, 2*p):
                    bad[v] = True
                while t % p == 0:
                    t //= p
            p += 2
        for v in range(first, u, 2):
            c = u*u + v*v
            if 3*c*c > n:
                break
            if bad[v]:
                continue
            real, imag = u*u - v*v, 2*u*v
            for sign in (1, -1):
                if v == 0 and sign < 0:
                    continue
                x = abs(2*real - sign*3*imag)
                y = abs(2*imag + sign*3*real)
                if x % 13 == 0 and y % 13 == 0:
                    continue
                a, b = min(x, y), max(x, y)
                if b * max(a, c) <= n:
                    total = (total + (a+b)*c + a*b) % MOD
        u += 1
    return total


if __name__ == "__main__":
    print(f"{solve(10**16):09d}")
