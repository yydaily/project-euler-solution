import numpy as np
from numba import njit

MOD = 1_000_000_007


@njit
def solve(n):
    phi = np.arange(n + 1, dtype=np.int32)
    for p in range(2, n + 1):
        if phi[p] == p:
            for j in range(p, n + 1, p):
                phi[j] -= phi[j] // p

    total = 2 * n  # k = n
    base = 1
    for m in range(2, n + 1):
        base = 2 * base % MOD
        weight = 2 * phi[m] if m % 2 == 0 else 3 * phi[m] // 2
        power = block = base
        subtotal = 0
        length = n // m
        while length > 1:
            if length & 1:
                subtotal = (block + power*subtotal) % MOD
            block = block*(1+power) % MOD
            power = power*power % MOD
            length >>= 1
        subtotal = (block + power*subtotal) % MOD
        total = (total + weight * subtotal) % MOD
    return total


if __name__ == "__main__":
    print(solve(10**7))
