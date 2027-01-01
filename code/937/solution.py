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
    composite = np.zeros(limit//16 + 1, dtype=np.uint8)
    flip = np.zeros(limit//8 + 1, dtype=np.uint8)
    for p in range(3, limit+1, 2):
        if composite[p//16] & (1 << (p//2 % 8)):
            continue
        if p*p <= limit:
            for j in range(p*p, limit+1, 2*p):
                composite[j//16] |= 1 << (j//2 % 8)
        if p % 8 < 5:
            continue
        exponent = old = 0
        square = next_square = p*p
        for j in range(p, limit+1, p):
            exponent += 1
            if j == next_square:
                next_square += square
                exponent += 1
                q = j // square
                while q % p == 0:
                    q //= p
                    exponent += 1
            new = parity(exponent)
            if old != new:
                flip[j//8] ^= 1 << (j % 8)
            old = new

    factorial, total = 1, 0
    odd = twos = 0
    mod = 10**9 + 7
    for n in range(1, limit+1):
        factorial = factorial*n % mod
        odd ^= (flip[n//8] >> (n % 8)) & 1
        q = n
        while q % 2 == 0:
            twos += 1
            q //= 2
        if odd == parity(twos):
            total += factorial
    return total % mod


if __name__ == "__main__":
    print(solve(100000000))
