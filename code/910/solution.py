import numpy as np
from numba import njit


@njit
def power(a, exponent, mod):
    value = 1
    while exponent:
        if exponent % 2:
            value = value * a % mod
        a = a * a % mod
        exponent //= 2
    return value


@njit
def compose(outer, inner, result, mod):
    width = len(outer)
    for x in range(width):
        value, slope = inner[x, 0], inner[x, 1]
        r = value % width
        result[x, 0] = (outer[r, 0] + (value-r)*outer[r, 1]) % mod
        result[x, 1] = slope * outer[r, 1] % (mod // width)


@njit
def residue(a, b, c, d, mod):
    # width divides mod, and width squared is a multiple of mod.
    width = 32 if mod == 512 else (3125 if mod == 1953125 else mod)
    period = mod // width
    table = np.empty((width, 2), np.int64)
    result = np.empty_like(table)
    temp = np.empty_like(table)
    for x in range(width):
        prev = power(x, c-1, mod) if c else 0
        p = prev*x % mod if c else 1
        table[x, 0] = p*(x+1) % mod
        table[x, 1] = (p + c*prev % mod * (x+1)) % period
    for layer in range(a + 1):
        for x in range(width):
            result[x, 0] = x*table[x, 0] % mod
            result[x, 1] = (table[x, 0] + x*table[x, 1]) % period
        repeats = b + (layer == 0)
        while repeats:
            if repeats % 2:
                compose(table, result, result, mod)
            repeats //= 2
            if repeats:
                compose(table, table, temp, mod)
                table, temp = temp, table
        table, result = result, table
    x = d % mod
    r = x % width
    return (table[r, 0] + (x-r)*table[r, 1]) % mod


def solve():
    args = (12, 345678, 9012345, 678)
    a = residue(*args, 512)
    b = residue(*args, 5**9)
    t = (a - b) * pow(5**9, -1, 512) % 512
    return (b + t * 5**9 + 90) % 10**9


if __name__ == "__main__":
    print(f"{solve():09d}")
