from numba import njit
import numpy as np

MOD = 135707531


@njit
def power(x, exponent):
    value = 1
    while exponent:
        if exponent & 1:
            value = value*x % MOD
        x = x*x % MOD
        exponent >>= 1
    return value


@njit
def solve(n):
    # Floors without incoming edges, then isolated proper cycles.
    total = n*(n-1) % MOD * power(n-2, n-1) % MOD
    inv = np.empty(n, dtype=np.int32)
    inv[1] = 1
    falling = n
    for k in range(2, n-1):
        inv[k] = MOD - MOD//k * inv[MOD % k] % MOD
        falling = falling * (n-k+1) % MOD
        cycles = falling * inv[k] % MOD
        total += cycles * power(n-k-1, n-k) % MOD
    return total % MOD


if __name__ == "__main__":
    print(solve(12344321))
