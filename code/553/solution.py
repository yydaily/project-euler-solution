import numpy as np
from numba import njit

MOD = 10**9 + 7


@njit
def multiply(a, b):
    out = np.zeros_like(a)
    for i in range(len(a)):
        for j in range(len(a)-i):
            out[i+j] = (out[i+j]+a[i]*b[j]) % MOD
    return out


@njit
def solve(n, k):
    inv = np.ones(n+1, dtype=np.int64)
    exp = np.ones_like(inv)
    h = np.ones_like(inv)
    derivative = np.zeros_like(inv)
    connected = np.zeros_like(inv)
    families = factorial = 1
    for i in range(1, n+1):
        if i > 1:
            inv[i] = MOD-MOD//i*inv[MOD % i] % MOD
        exp[i] = exp[i-1]*inv[i] % MOD
        factorial = factorial*i % MOD
        families = 2*families*families % MOD
        h[i] = families*exp[i] % MOD
        # z H' = H * (z log(H)').
        v = i*h[i]
        for j in range(1, i):
            v = (v-derivative[j]*h[i-j]) % MOD
        derivative[i] = v
        connected[i] = v*inv[i] % MOD
    connected[1] -= 1  # an unused label is not a component

    power = connected.copy()
    bit = 1
    while 2*bit <= k:
        bit *= 2
    while bit > 1:
        bit //= 2
        power = multiply(power, power)
        if k & bit:
            power = multiply(power, connected)
    total = 0
    for i in range(n+1):
        total = (total+power[i]*exp[n-i]) % MOD
    return total*factorial % MOD * exp[k] % MOD


if __name__ == "__main__":
    print(solve(10000, 10))
