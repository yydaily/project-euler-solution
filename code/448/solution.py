from math import isqrt
import numpy as np

MOD = 999_999_017


def triangle(x):
    x = x % MOD
    return x*(x+1)//2 % MOD


def solve(n):
    limit = min(n, 2_000_000)
    index = np.arange(limit+1, dtype=np.int64)
    phi = index.copy()
    for p in range(2, limit+1):
        if phi[p] == p:
            phi[p::p] -= phi[p::p] // p
    delta = index * phi % MOD
    small = delta.cumsum() % MOD
    last = n//(limit+1)
    large = np.zeros(last+1, dtype=np.int64)
    for i in range(last, 0, -1):
        x = n//i
        root = isqrt(x)
        d = index[1:root+1]
        q = x//d
        value = x*(x+1)*(2*x+1)//6
        tail = triangle(q) - triangle(root)
        value -= int((tail * delta[1:root+1] % MOD).sum())
        cut = min(root, x//(limit+1))
        value -= int((d[1:cut] * large[i*d[1:cut]] % MOD).sum())
        value -= int((d[cut:] * small[q[cut:]] % MOD).sum())
        large[i] = value % MOD

    # Sum W(n//i) for i <= last directly and swap the other two sums.
    count = (n//index[1:] - last) % MOD
    total = n + int(large.sum()) + int((count * delta[1:] % MOD).sum())
    return total * ((MOD+1)//2) % MOD


if __name__ == "__main__":
    print(solve(99_999_999_019))
