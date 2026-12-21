import numpy as np
from numba import njit

MOD = 1234567891


@njit
def choose(f, inv, n, k):
    if k < 0 or n < k:
        return 0
    return f[n]*inv[k] % MOD * inv[n-k] % MOD


@njit
def solve(k, n):
    # n is even. The initial empty tuple cancels in the correction.
    size = n+k
    f = np.ones(size+1, dtype=np.int32)
    inv = np.ones(size+1, dtype=np.int32)
    for i in range(1, size+1):
        f[i] = f[i-1]*i % MOD
    x, e, v = f[size], MOD-2, 1
    while e:
        if e % 2:
            v = v*x % MOD
        e //= 2
        x = x*x % MOD
    inv[size] = v
    for i in range(size, 0, -1):
        inv[i-1] = inv[i]*i % MOD

    m, t = n//2, k//2
    even = 0
    for j in range(0, k+1, 2):
        even += choose(f, inv, n+j-1, j)
    first = 0 if m%2 and k%2 else choose(f, inv, m+m//2+t, t)
    second = 0
    for j in range(k%2, min(m-1, k)+1, 2):
        r = (k-j)//2
        term = choose(f, inv, m-1, j) * choose(f, inv, n+r-1, r) % MOD
        second += -term if j%2 else term
    return (even - (first+second) % MOD * ((MOD+1)//2)) % MOD


if __name__ == "__main__":
    print(solve(10**7, 10**7))
