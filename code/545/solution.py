from numba import njit
import numpy as np


@njit
def prime(n):
    if n < 2 or n % 2 == 0:
        return n == 2
    d = n-1
    while d % 2 == 0:
        d //= 2
    for base in (2, 7, 61):
        if base % n == 0:
            continue
        x, a, e = 1, base, d
        while e:
            if e & 1:
                x = x*a % n
            a = a*a % n
            e //= 2
        if x == 1:
            continue
        e = d
        while e < (n-1)//2 and x != n-1:
            x = x*x % n
            e *= 2
        if x != n-1:
            return False
    return True


@njit
def solve(target):
    limit = 3000000
    bad = np.zeros(limit+1, dtype=np.bool_)
    for i in range(1, limit+1):
        if bad[i]:
            continue
        # Any new forbidden prime must have p-1 = d*i with d dividing 308.
        for d in (1, 2, 4, 7, 11, 14, 22, 28, 44, 77, 154, 308):
            p = d*i+1
            if 20010 % p and prime(p):
                bad[i::i] = True
                break
        else:
            target -= 1
            if target == 0:
                return 308*i
    raise ValueError("increase sieve bound")


if __name__ == "__main__":
    print(solve(100000))
