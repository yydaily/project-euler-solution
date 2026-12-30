import numpy as np
from numba import njit


@njit
def mask(x, base):
    bits = 0
    while x:
        bits |= 1 << (x % base)
        x //= base
    return bits


@njit
def search(n, x, unused, table, result, left=0):
    if unused:
        if 3 <= left <= 5 and n % 2 == 0:
            # The low base-(n-1) digits include a forced zero.
            b = n-1
            lo = x*n**left // b**left
            hi = ((x+1)*n**left-1) // b**left
            for h in range(lo, hi+1):
                missing = (1 << b) - 2
                while h:
                    missing &= ~table[h % len(table)]
                    h //= len(table)
                for _ in range(left-1):
                    missing &= missing-1
                if not missing:
                    break
            else:
                return
        choices = unused
        while choices and result[0]:
            bit = choices & -choices
            choices -= bit
            digit = 0
            while (1 << digit) != bit:
                digit += 1
            search(n, x*n + digit, unused ^ bit, table, result, left-1)
        return
    # For even n the units digit in base n-1 is zero.
    b = n-1
    q = x // b
    bits = 1 if n % 2 == 0 else mask(x, b)
    while q and n % 2 == 0:
        bits |= table[q % len(table)]
        q //= len(table)
    if bits != (1 << b) - 1:
        return
    for base in range(n-2, 1, -1):
        if mask(x, base) != (1 << base) - 1:
            return
    result[0] -= 1
    result[1] += x


@njit
def solve(n, count):
    table = np.empty((n-1)**4, dtype=np.int32)
    for i in range(len(table)):
        table[i] = mask(i, n-1)
    result = np.array([count, 0], dtype=np.int64)
    for first in range(1, n):
        search(n, first, ((1 << n)-1) ^ (1 << first), table, result, n-1)
    assert result[0] == 0
    return result[1]


if __name__ == "__main__":
    print(solve(12, 10))
