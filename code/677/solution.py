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
def pair_count(f, n):
    result = 0
    for i in range(1, (n+1)//2):
        result = (result+f[i]*f[n-i]) % MOD
    if n % 2 == 0:
        half = f[n//2]
        result = (result+half*(half+1)//2) % MOD
    return result


@njit
def triple_count(f, pairs, n):
    triples = conv(f, pairs, n)+conv(f, f, n, 2)
    if n % 3 == 0:
        triples += f[n//3]
    return triples*333333336 % MOD


@njit
def extend(f, pairs, n):
    pairs[n] = pair_count(f, n)
    return triple_count(f, pairs, n)


@njit
def solve(n):
    a, c, y, a2, c2, a3 = np.zeros((6, n+1), dtype=np.int64)
    for m in range(n):
        a3[m] = extend(a, a2, m)
        c2[m] = pair_count(c, m)
        c[m+1] = (2*(int(m == 0)+a[m]+a2[m])+a3[m]) % MOD
        y[m+1] = (int(m == 0)+c[m]+c2[m]) % MOD
        a[m+1] = (c[m+1]+y[m+1]) % MOD

    m = n-1
    c3 = triple_count(c, c2, m)
    a4 = conv(a, a3, m)+conv(a, a2, m, 2)+conv(a, a, m, 3)
    if m % 4 == 0:
        a4 += a[m//4]
    vertices = a[n]+a4*250000002 % MOD+a3[m]+c3
    directed = conv(a, a, n)-conv(y, y, n)
    fixed = c[n//2] if n % 2 == 0 else 0
    return (vertices-(directed-fixed)*500000004) % MOD


if __name__ == "__main__":
    print(solve(10000))
