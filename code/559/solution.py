import numpy as np
from numba import njit

MOD = 1000000123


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
def solve(n, rows, first, last):
    f = np.ones(n+1, dtype=np.int64)
    for i in range(1, n+1):
        f[i] = f[i-1]*i % MOD
    factor = power(f[n], rows)
    inv = power(f[n], MOD-2)
    for i in range(n, 0, -1):
        f[i] = power(inv, rows)
        inv = inv*i % MOD

    total = 0
    d = np.ones(n//2+1, dtype=np.int64)
    for k in range(first, last+1):
        m = (n-1)//k
        full = n % k == 0
        end = (m+1)//2 if full else m
        # Coefficients of the reciprocal of sum f[k*i] z^i.
        for j in range(1, end+1):
            v = 0
            for i in range(1, j+1):
                v += d[j-i]*f[k*i]
                if i % 8 == 0:
                    v %= MOD
            d[j] = (-v) % MOD
        value = 0
        if full:
            # For k dividing n we only need [z^(m+1)] F(z) D_half(z)^2.
            for i in range(end+1):
                v = 0
                for j in range(i):
                    v += d[j]*f[n-(i+j)*k]
                    if j % 8 == 7:
                        v %= MOD
                v = (2*(v % MOD) + d[i]*f[n-2*i*k]) % MOD
                value = (value + d[i]*v) % MOD
        else:
            for i in range(m+1):
                value = (value + d[i]*f[n-i*k]) % MOD
        total += value if m % 2 == 0 else -value
    return total % MOD * factor % MOD


if __name__ == "__main__":
    print(solve(50000, 50000, 1, 50000))
