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
    inv = np.empty_like(fac)
    h = np.zeros(P, dtype=np.int32)
    fac[0] = 1
    for i in range(1, P):
        fac[i] = mul(fac[i-1], i)
    # Wilson's theorem gives fac[-1] = -1 mod P.
    inv[P-1] = MOD-2-fac[P-1]
    for i in range(P-1, 0, -1):
        inv[i-1] = mul(inv[i], i)
    for i in range(1, P):
        h[i] = (h[i-1]+(fac[i-1] % P)*(inv[i] % P)) % P
    return fac, inv, h


@njit
def choose(n, k, fac, inv, h):
    if k < 0 or n < k:
        return 0
    r = n-k
    value, correction, carries = 1, 0, 0
    while n:
        a, b, c = n % P, k % P, r % P
        n, k, r = n//P, k//P, r//P
        carries += n-k-r
        if carries >= 2:
            return 0
        value = mul(value, mul(fac[a], mul(inv[b], inv[c])))
        correction += (n % P)*h[a] - (k % P)*h[b] - (r % P)*h[c]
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
