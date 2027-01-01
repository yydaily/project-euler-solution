import numpy as np
from numba import njit

MOD = 1000000007


@njit
def solve(n):
    half = n//2
    f = np.zeros(n+1, dtype=np.int32)
    inv = np.empty(half+1, dtype=np.int32)
    composite = np.zeros(n+1, dtype=np.bool_)
    power = product = 1
    for i in range(1, n+1):
        power = power*2 % MOD
        f[i] = power-1
        if i <= half:
            inv[i] = product
            product = product*f[i] % MOD
    if not product:
        raise ArithmeticError("Non-invertible value")
    back, e = 1, MOD-2
    while e:
        if e % 2:
            back = back*product % MOD
        product = product*product % MOD
        e //= 2
    for i in range(half, 0, -1):
        inv[i] = inv[i]*back % MOD
        back = back*f[i] % MOD

    # Multiplicative inversion yields Phi_i(2).
    for p in range(2, n+1):
        if composite[p]:
            continue
        for i in range(n//p, 0, -1):
            j = i*p
            if i > 1:
                composite[j] = True
            f[j] = np.int64(f[j])*inv[i] % MOD
            if j <= half:
                inv[j] = np.int64(inv[j])*f[i] % MOD
    for i in range(1, n+1):
        f[i] += 1
    for p in range(2, n+1):
        if not composite[p]:
            for i in range(1, n//p+1):
                f[i*p] = np.int64(f[i*p])*f[i] % MOD
    for p in range(2, n+1):
        if not composite[p]:
            for i in range(n//p, 0, -1):
                f[i*p] = (f[i*p]-f[i]) % MOD
    return f.sum() % MOD


if __name__ == "__main__":
    print(solve(10000000))
