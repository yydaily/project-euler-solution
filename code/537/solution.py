import numpy as np
from numba import njit

MOD = 1004535809


@njit
def power(x, e):
    result = 1
    while e:
        if e & 1:
            result = result*x % MOD
        x = x*x % MOD
        e >>= 1
    return result


@njit
def transform(a, inverse):
    n = len(a)
    j = 0
    for i in range(1, n):
        bit = n >> 1
        while j & bit:
            j ^= bit
            bit >>= 1
        j ^= bit
        if i < j:
            a[i], a[j] = a[j], a[i]
    size = 2
    while size <= n:
        root = power(3, (MOD-1)//size)
        if inverse:
            root = power(root, MOD-2)
        half = size//2
        for i in range(0, n, size):
            w = 1
            for t in range(i, i+half):
                x, y = a[t], w*a[t+half] % MOD
                a[t], a[t+half] = (x+y) % MOD, (x-y) % MOD
                w = w*root % MOD
        size *= 2
    if inverse:
        inv = power(n, MOD-2)
        for i in range(n):
            a[i] = a[i]*inv % MOD


@njit
def solve(n, k):
    size = 1
    while size <= 3*n:
        size *= 2
    base = np.zeros(size, dtype=np.int64)
    sieve = np.ones(300000, dtype=np.bool_)
    last, i = 1, 0
    for p in range(2, len(sieve)):
        if sieve[p]:
            base[i] = p-last
            last = p
            i += 1
            if i > n:
                break
            sieve[p*p::p] = False
    assert i > n
    if k == 0:
        return 1 if n == 0 else 0
    a = base.copy()
    transform(base, False)

    # The leading bit is already in a. One transform pair covers a^2 or a^2*base.
    bit = 1
    while bit <= k//2:
        bit *= 2
    bit >>= 1
    while bit:
        transform(a, False)
        for j in range(size):
            a[j] = a[j]*a[j] % MOD
            if k & bit:
                a[j] = a[j]*base[j] % MOD
        transform(a, True)
        a[n+1:] = 0
        bit >>= 1
    return a[n]


if __name__ == "__main__":
    print(solve(20000, 20000))
