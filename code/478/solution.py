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

    half = bad = 0
    for q in range(1, n+1):
        # Primitive directions of span q have the same number of mixtures.
        size = 0
        limit = n//q
        for d in range(1, limit+1):
            if mu[d]:
                t = limit//d
                size += mu[d]*((n//d+1)*t-q*t*(t+1)//2)
        half = (half+3*phi[q]*(size % PERIOD)) % PERIOD
        bad = (bad+6*phi[q]*(1-power(PERIOD-size % PERIOD))) % MOD

    choices = power(half)
    return (2*choices*choices-1-bad*choices) % MOD


if __name__ == "__main__":
    print(solve(10_000_000))
