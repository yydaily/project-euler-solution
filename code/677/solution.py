import numpy as np
from numba import njit

MOD = 1_000_000_007


@njit
def conv(a, b, n, step=1):
    result = 0
    for i in range(1, n//step+1):
        result = (result+a[i]*b[n-i*step]) % MOD
    return result


@njit
def extend(f, pairs, n):
    # Multisets of two and three planted trees of total size n.
    pairs[n] = (conv(f, f, n)+(f[n//2] if n % 2 == 0 else 0))*500000004 % MOD
    triples = conv(f, pairs, n)+conv(f, f, n, 2)
    if n % 3 == 0:
        triples += f[n//3]
    return triples*333333336 % MOD


@njit
def solve(n):
    a, c, y, a2, c2, a3 = np.zeros((6, n+1), dtype=np.int64)
    c3 = 0
    for m in range(n):
        a3[m] = extend(a, a2, m)
        c3 = extend(c, c2, m)
        c[m+1] = (2*(int(m == 0)+a[m]+a2[m])+a3[m]) % MOD
        y[m+1] = (int(m == 0)+c[m]+c2[m]) % MOD
        a[m+1] = (c[m+1]+y[m+1]) % MOD

    m = n-1
    a4 = conv(a, a3, m)+conv(a, a2, m, 2)+conv(a, a, m, 3)
    if m % 4 == 0:
        a4 += a[m//4]
    vertices = a[n]+a4*250000002 % MOD+a3[m]+c3
    directed = conv(a, a, n)-conv(y, y, n)
    fixed = c[n//2] if n % 2 == 0 else 0
    return (vertices-(directed-fixed)*500000004) % MOD


if __name__ == "__main__":
    print(solve(10000))
