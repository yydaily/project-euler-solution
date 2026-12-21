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
def residue(a, b, c, d, mod):
    table = np.empty(mod, np.int32)
    for x in range(mod):
        table[x] = power(x, c, mod) * (x + 1) % mod
    for layer in range(a + 1):
        result = np.empty(mod, np.int32)
        for x in range(mod):
            result[x] = x * table[x] % mod
        repeats = b + (layer == 0)
        while repeats:
            if repeats % 2:
                result = table[result]
            repeats //= 2
            if repeats:
                table = table[table]
        table = result
    return table[d % mod]


def solve():
    args = (12, 345678, 9012345, 678)
    a = residue(*args, 512)
    b = residue(*args, 5**9)
    t = (a - b) * pow(5**9, -1, 512) % 512
    return (b + t * 5**9 + 90) % 10**9


if __name__ == "__main__":
    print(f"{solve():09d}")
