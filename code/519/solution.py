import numpy as np
from numba import njit

MOD = 10**9


@njit
def solve(n):
    # A(z) and A(z^2), truncated after z^n.
    a = np.zeros(n+1, dtype=np.int64)
    b = np.zeros_like(a)
    parts = np.zeros_like(a)
    a[0] = b[0] = parts[0] = 1
    k = 1
    while k*k <= n:
        sign = -1 if k % 2 else 1
        for i in range(k, n-k*k+1):
            parts[i] = (parts[i]+parts[i-k]) % MOD
        for i in range(k*k, n+1):
            term = sign * parts[i-k*k]
            a[i] += term
            if i+k <= n:
                b[i+k] += term
        k += 1

    num = (2*b - 2*a) % MOD
    num[1:] = (num[1:] - b[:-1]) % MOD
    den = (b - 2*num) % MOD
    # Divide by den, whose constant term is 1.
    for i in range(1, n+1):
        value = 3*num[i]
        for j in range(1, i):
            value -= den[j]*num[i-j]
            if j % 8 == 0:
                value %= MOD
        num[i] = value % MOD
    return num[n]


if __name__ == "__main__":
    print(f"{solve(20000):09d}")
