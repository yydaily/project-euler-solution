from numba import njit
import numpy as np

MOD = 10**9 + 7


@njit
def power(x, e, p):
    y = 1
    while e:
        if e & 1:
            y = y*x % p
        x = x*x % p
        e //= 2
    return y


@njit
def transform(a, p, inverse):
    n = len(a)
    j = 0
    for i in range(1, n):
        bit = n//2
        while j & bit:
            j ^= bit
            bit //= 2
        j ^= bit
        if i < j:
            a[i], a[j] = a[j], a[i]
    h = 1
    while h < n:
        e = (p-1)//(2*h)
        root = power(3, p-1-e if inverse else e, p)
        for i in range(0, n, 2*h):
            w = 1
            for j in range(i, i+h):
                x, y = a[j], a[j+h]*w % p
                a[j], a[j+h] = (x+y) % p, (x-y+p) % p
                w = w*root % p
        h *= 2


@njit
def solve(k, n):
    size = 1
    while size <= 2*k:
        size *= 2
    fact = np.ones(k+1, dtype=np.int64)
    for i in range(1, k+1):
        fact[i] = fact[i-1]*i % MOD
    inv = fact.copy()
    inv[k] = power(fact[k], MOD-2, MOD)
    for i in range(k, 0, -1):
        inv[i-1] = inv[i]*i % MOD

    # Recover each exact convolution coefficient in mixed radix.
    value = np.zeros(k+1, dtype=np.int64)
    scale = 1
    first = np.zeros(k+1, dtype=np.int64)
    second = first.copy()
    p1, p2, p3 = 998244353, 1004535809, 469762049
    for p in (p1, p2, p3):
        a = np.zeros(size, dtype=np.int64)
        for i in range(k+1):
            a[i] = power(inv[i], 16, MOD) % p
        transform(a, p, False)
        norm = power(size, p-2, p)
        for i in range(size):
            a[i] = a[i]*a[i] % p * norm % p
        transform(a, p, True)
        base = 1 if p == p1 else (p1 if p == p2 else p1*p2)
        recip = power(base % p, p-2, p)
        for i in range(k+1):
            digit = (a[i] - (first[i]+p1*second[i]) % p + p) % p * recip % p
            if p == p1:
                first[i] = digit
            elif p == p2:
                second[i] = digit
            value[i] = (value[i] + digit*scale) % MOD
        scale = scale*p % MOD

    mu = (power(2, n//k, MOD)-2+MOD) % MOD
    total = 0
    for i in range(k+1):
        choose = fact[k]*inv[i] % MOD * inv[k-i] % MOD
        ways = value[i]*power(fact[i], 16, MOD) % MOD
        total = (total*mu + choose*ways) % MOD
    return total


if __name__ == "__main__":
    print(solve(100000, 10**16))
