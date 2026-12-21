import numpy as np
from numba import njit


@njit
def parity(x):
    x ^= x >> 16
    x ^= x >> 8
    x ^= x >> 4
    return (0x6996 >> (x & 15)) & 1


@njit
def solve(limit):
    composite = np.zeros(limit//2 + 1, dtype=np.uint8)
    flip = np.zeros(limit + 1, dtype=np.uint8)
    for p in range(3, limit+1, 2):
        if composite[p//2]:
            continue
        if p*p <= limit:
            for j in range(p*p, limit+1, 2*p):
                composite[j//2] = 1
        if p % 8 < 5:
            continue
        exponent = old = 0
        for j in range(p, limit+1, p):
            exponent += 1
            if p*p <= limit:
                q = j // p
                while q % p == 0:
                    q //= p
                    exponent += 1
            new = parity(exponent)
            flip[j] ^= old ^ new
            old = new

    factorial, total = 1, 0
    odd = twos = 0
    mod = 10**9 + 7
    for n in range(1, limit+1):
        factorial = factorial*n % mod
        odd ^= flip[n]
        q = n
        while q % 2 == 0:
            twos += 1
            q //= 2
        if odd == parity(twos):
            total += factorial
    return total % mod


if __name__ == "__main__":
    print(solve(100000000))
