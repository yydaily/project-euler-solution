import numpy as np
from numba import njit


@njit
def inverse(a, m):
    x, y, b = 1, 0, m
    while b:
        q = a//b
        a, b = b, a % b
        x, y = y, x-q*y
    return x % m


@njit
def solve(n):
    limit = (n-1)//2
    factor = np.arange(limit+1, dtype=np.int64)
    for p in range(2, int(np.sqrt(limit))+1):
        if factor[p] == p:
            for j in range(p*p, limit+1, p):
                factor[j] = p

    total = 0
    roots = np.empty(256, dtype=np.int64)
    for d in range(1, limit+1):
        roots[0] = 1 if d == 1 else 0
        length = base = 1
        left = d
        while left > 1:
            p = factor[left]
            power = 1
            while left % p == 0:
                power *= p
                left //= p
            ways = 2 if p != 2 or power == 4 else (1 if power == 2 else 4)
            inv = inverse(base, power)
            for i in range(length):
                x = roots[i]
                for j in range(ways):
                    target = (1 if j % 2 == 0 else -1) + (j//2)*(power//2)
                    roots[i+j*length] = x + base*(((target-x)*inv) % power)
            length *= ways
            base *= power

        for i in range(length):
            first = 2*d + roots[i]
            if first > n:
                continue
            c = (n-first)//d + 1
            tri = c*(c-1)//2
            total += c*((first*first-1)//d) + 2*first*tri + d*tri*(2*c-1)//3
    return total


if __name__ == "__main__":
    print(solve(2_000_000))
