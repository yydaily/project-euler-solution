from math import gcd

from numba import njit

MOD = 10**9


@njit
def solve(n):
    total = 0
    a = 1
    while a**4 <= n:
        u = a**4
        b = a + 2
        while u + b**4 <= 2*n:
            v = b**4
            if gcd(a, b) == 1:
                total = (total + (v-u)//8 + a*b + (u+v)//2) % MOD
            b += 2
        b = 1
        while 4*(u + 4*b**4) <= n:
            v = 4*b**4
            if gcd(a, b) == 1:
                total = (total + abs(u-v) + 4*a*b + 4*(u+v)) % MOD
            b += 1
        a += 2
    return total


if __name__ == "__main__":
    print(f"{solve(10**16):09d}")
