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
def search(n, x, unused, table, result):
    if unused:
        choices = unused
        while choices and result[0]:
            bit = choices & -choices
            choices -= bit
            digit = 0
            while (1 << digit) != bit:
                digit += 1
            search(n, x*n + digit, unused ^ bit, table, result)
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
        search(n, first, ((1 << n)-1) ^ (1 << first), table, result)
    assert result[0] == 0
    return result[1]


if __name__ == "__main__":
    print(solve(12, 10))
