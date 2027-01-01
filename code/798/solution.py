import numpy as np
from numba import njit

MOD = 1000000007


@njit
def power(a, e):
    r = 1
    while e:
        if e % 2:
            r = r*a % MOD
        a = a*a % MOD
        e //= 2
    return r


@njit
def distribution(n):
    size = 1
    while size < n:
        size *= 2
    f = np.zeros(size, dtype=np.int32)
    inv = np.zeros(n+1, dtype=np.int32)
    inv[1] = 1
    for i in range(2, n+1):
        inv[i] = MOD - MOD//i*inv[MOD%i] % MOD
    even, x = power(2, n-1), 1
    for m in range((n+1)//2):
        odd = (even-x) % MOD
        y = x*(n-2*m-1) % MOD * inv[m+1] % MOD
        next_x = y*(n-2*m-2) % MOD * inv[n-m-1] % MOD
        next_even = (odd-y+next_x) % MOD * ((MOD+1)//2) % MOD
        f[2*m] = (even-next_even) % MOD
        if 2*m+1 < n:
            f[2*m+1] = (odd-next_even+next_x) % MOD
        even, x = next_even, next_x
    f[0] = (f[0]+1) % MOD
    return f


@njit
def solve(n, suits):
    f = distribution(n)
    h = 1
    while h < len(f):
        for i in range(0, len(f), 2*h):
            for j in range(i, i+h):
                a, b = f[j], f[j+h]
                plus, minus = a+b, a-b
                f[j] = plus-MOD if plus >= MOD else plus
                f[j+h] = minus+MOD if minus < 0 else minus
        h *= 2
    total = 0
    for v in f:
        total += power(np.int64(v), suits)
    return total % MOD * power(len(f), MOD-2) % MOD


if __name__ == "__main__":
    print(solve(10000000, 10000000))
