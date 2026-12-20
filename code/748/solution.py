from math import gcd

from numba import njit

MOD = 10**9


@njit
def solve(n):
    total = 0
    u = 1
    while 2*u**4 <= n:
        for v in range(1 - u % 2, u, 2):
            c = u*u + v*v
            if 2*c*c > n:
                break
            if gcd(u, v) != 1:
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
