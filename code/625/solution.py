import numpy as np
from numba import njit

MOD = 998244353


@njit
def triangle(x):
    x %= MOD
    return x*(x+1)//2 % MOD


@njit
def solve(n):
    cutoff = min(n, 10**7)
    small = np.arange(cutoff+1, dtype=np.int32)
    for p in range(2, cutoff+1):
        if small[p] == p:
            for i in range(p, cutoff+1, p):
                small[i] -= small[i]//p
    for i in range(1, cutoff+1):
        small[i] = (small[i]+small[i-1]) % MOD

    last = n//(cutoff+1)
    large = np.zeros(last+1, dtype=np.int64)
    for i in range(last, 0, -1):
        x = n//i
        value = triangle(x)
        # Split d*j <= x at j = root. One division serves both sums.
        root = int(x**0.5)
        for left in range(1, root+1):
            q = x//left
            phi = small[left]-small[left-1]
            if phi < 0:
                phi += MOD
            value -= phi*(q-root)
            if left > 1:
                value -= small[q] if q <= cutoff else large[i*left]
        large[i] = value % MOD

    total = 0
    left = 1
    while left <= n:
        q = n//left
        right = n//q
        prefix = small[q] if q <= cutoff else large[left]
        total += (triangle(right)-triangle(left-1))*prefix % MOD
        left = right+1
    return total % MOD


if __name__ == "__main__":
    print(solve(10**11))
