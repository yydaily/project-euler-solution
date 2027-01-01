import numpy as np
from numba import njit


@njit
def mark(bits, size, k):
    i = min(k, size-k)
    bits[i >> 3] |= 1 << (i & 7)


@njit
def solve(n):
    size = n*n
    bits = np.zeros(size//16 + 1, dtype=np.uint8)
    for a in range(1, n+1):
        for b in range(a, n+1):
            mark(bits, size, a*b)
        for b in range(1, n-a):
            c = n-a-b
            ab = 2*a*b
            mark(bits, size, a*a+c*c+ab)
            if b > c:
                mark(bits, size, a*a+ab)
            if a <= b:
                mark(bits, size, a*a+b*b)
                mark(bits, size, c*c+ab)
                if b <= c:
                    mark(bits, size, a*a+b*b+c*c)
                    mark(bits, size, a*b+b*c+c*a)

    # Subtract one for each threshold (3, 2, 1) met by a given k.
    total = 4*(size+1)
    for threshold in (3, 2):
        if threshold == 2:
            bits[:] = 0
            mark(bits, size, 0)
            for a in range(1, n):
                mark(bits, size, a*a)
                mark(bits, size, 2*a*(n-a))
        for x in bits:
            while x:
                total -= 2
                x &= x-1
        if size % 2 == 0:
            total += (bits[-1] >> ((size//2) & 7)) & 1
    return total - 2


if __name__ == "__main__":
    print(solve(10000))
