import numpy as np
from numba import njit

MOD = 1111124111
P, Q, R = 998244353, 1004535809, 469762049


@njit
def power(a, e, p):
    result = 1
    while e:
        if e & 1:
            result = result*a % p
        a = a*a % p
        e //= 2
    return result


@njit
def transform(a, p, inverse):
    size = len(a)
    j = 0
    for i in range(1, size):
        bit = size//2
        while j & bit:
            j ^= bit
            bit //= 2
        j ^= bit
        if i < j:
            a[i], a[j] = a[j], a[i]
    half = 1
    while half < size:
        step = (p-1)//(2*half)
        root = power(3, p-1-step if inverse else step, p)
        for i in range(0, size, 2*half):
            w = 1
            for j in range(i, i+half):
                x, y = a[j], a[j+half]*w % p
                a[j] = x+y-p if x+y >= p else x+y
                a[j+half] = x-y+p if x < y else x-y
                w = w*root % p
        half *= 2
    if inverse:
        scale = power(size, p-2, p)
        for i in range(size):
            a[i] = a[i]*scale % p


@njit
def product(a, b, m, start):
    # Return one half of the cyclic convolution of length 2*m.
    residues = np.empty((3, m), dtype=np.int64)
    for j, p in enumerate((P, Q, R)):
        x = np.zeros(2*m, dtype=np.int64)
        y = np.zeros(2*m, dtype=np.int64)
        for i in range(min(len(a), 2*m)):
            x[i] = a[i] % p
        for i in range(m):
            y[i] = b[i] % p
        transform(x, p, False)
        transform(y, p, False)
        for i in range(2*m):
            x[i] = x[i]*y[i] % p
        transform(x, p, True)
        residues[j] = x[start:start+m]

    inv_p = power(P, Q-2, Q)
    inv_pq = power(P*Q % R, R-2, R)
    result = np.empty(m, dtype=np.int64)
    for i in range(m):
        x, y, z = residues[0, i], residues[1, i], residues[2, i]
        t = (y-x+Q)*inv_p % Q
        pair = x+P*t
        u = (z-pair%R+R)*inv_pq % R
        result[i] = (pair+(P*Q % MOD)*u) % MOD
    return result


@njit
def solve(n):
    size = 1
    while size <= n:
        size *= 2
    coeff = np.zeros(size, dtype=np.int64)
    prev, term = 0, 1
    for k in range(1, n+1):
        for j in range(k, n+1, k):
            coeff[j] += term
        prev, term = term, (prev-term) % MOD
    coeff %= MOD

    # Extend the inverse of 1-coeff from m to 2*m terms.
    f = np.zeros(size, dtype=np.int64)
    f[0] = 1
    m = 1
    while m < size:
        residual = product(coeff, f, m, m)
        f[m:2*m] = product(residual, f, m, 0)
        m *= 2
    return f[n]


if __name__ == "__main__":
    print(solve(100000))
