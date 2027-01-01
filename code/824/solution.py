import numpy as np
from numba import njit

P = 10000019
MOD = P*P


@njit
def mul(a, b):
    x, y = a % P, b % P
    return (x*y + ((a//P*y + b//P*x) % P)*P) % MOD


@njit
def tables():
    fac = np.empty(P, dtype=np.int64)
    h = np.zeros(P, dtype=np.int32)
    fac[0] = 1
    for i in range(1, P):
        fac[i] = mul(fac[i-1], i)
    # Mirrored factorials supply the inverse factors up to sign and a correction.
    inv = fac[::-1]
    wilson = (fac[P-1]+1)//P
    for i in range(1, (P+1)//2):
        pair = mul(fac[i], inv[i])
        if i % 2:
            pair = MOD-pair
        h[i] = (wilson - (pair+1)//P) % P
        h[P-1-i] = h[i]
    return fac, inv, h


@njit
def choose(n, k, fac, inv, h):
    if k < 0 or n < k:
        return 0
    r = n-k
    wilson = (fac[P-1]+1)//P
    value, correction, carries = 1, 0, 0
    while n:
        a, b, c = n % P, k % P, r % P
        n, k, r = n//P, k//P, r//P
        carries += n-k-r
        if carries >= 2:
            return 0
        value = mul(value, mul(fac[a], mul(inv[b], inv[c])))
        if (b+c) % 2:
            value = MOD-value
        correction += (n % P)*h[a] - (k % P+1)*h[b] - (r % P+1)*h[c] + 2*wilson
    if carries:
        return (-value % P)*P
    return mul(value, 1+(correction % P)*P)


@njit
def solve(n, k):
    fac, inv, h = tables()
    total = 0
    for j in range(k//n+1):
        m, t = n*(n-2*j), k-n*j
        coeff = choose(m-t, t, fac, inv, h) + choose(m-t-1, t-1, fac, inv, h)
        term = mul(choose(n, j, fac, inv, h), coeff % MOD)
        total += -term if n*j % 2 else term
        total %= MOD
    return total


if __name__ == "__main__":
    print(solve(10**9, 10**15))
