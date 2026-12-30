import numpy as np
from numba import njit

MOD = 11**8
PERIOD = 10*11**7


@njit
def power(exponent):
    result, base = 1, 2
    while exponent:
        if exponent & 1:
            result = result*base % MOD
        base = base*base % MOD
        exponent //= 2
    return result


@njit
def solve(n):
    phi = np.arange(n+1, dtype=np.int32)
    mu = np.ones(n+1, dtype=np.int8)
    for p in range(2, n+1):
        if phi[p] != p:
            continue
        for j in range(p, n+1, p):
            phi[j] -= phi[j]//p
            mu[j] *= -1
        for j in range(p*p, n+1, p*p):
            mu[j] = 0

    # Group Mobius weights by the distinct quotients n // d.
    capacity = 2*int(np.sqrt(n)) + 2
    quot = np.empty(capacity, dtype=np.int64)
    coeff = np.empty(capacity, dtype=np.int64)
    blocks = 0
    d = 1
    while d <= n:
        m = n//d
        end = n//m
        w = 0
        while d <= end:
            w += mu[d]
            d += 1
        if w:
            quot[blocks] = m
            coeff[blocks] = w
            blocks += 1

    half = bad = 0
    lo = 1
    while lo <= n:
        hi = n//(n//lo)
        # Within this block size decreases by a constant at every step.
        size = drop = 0
        for i in range(blocks):
            m = quot[i]
            if m < lo:
                break
            t = m//lo
            tri = t*(t+1)//2
            size += coeff[i]*((m+1)*t-lo*tri)
            drop += coeff[i]*tri
        inv = power(PERIOD-size % PERIOD)
        ratio = power(drop % PERIOD)
        for q in range(lo, hi+1):
            half = (half+3*phi[q]*(size % PERIOD)) % PERIOD
            bad = (bad+6*phi[q]*(1-inv)) % MOD
            size -= drop
            inv = inv*ratio % MOD
        lo = hi+1

    choices = power(half)
    return (2*choices*choices-1-bad*choices) % MOD


if __name__ == "__main__":
    print(solve(10_000_000))
