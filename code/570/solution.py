from math import gcd
from numba import njit


@njit
def power(base, exp, mod):
    result = 1
    while exp:
        if exp & 1:
            result = result * base % mod
        base = base * base % mod
        exp >>= 1
    return result


@njit
def solve(n):
    total = 0
    for m in range(2, n):
        mod = 7*m + 10
        value = power(2, 2*m-1, mod) - power(3, m-1, mod)
        total += 6*gcd(mod, abs(value))
    return total


if __name__ == "__main__":
    print(solve(10**7))
