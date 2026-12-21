import numpy as np
from numba import njit


@njit
def search(n, x, y, u, v, k, fib):
    # x >= y and u*x + v*y = 1. Return n if this prefix cannot work.
    if x*fib[k+1] + y*fib[k] < n or x+k*y > n:
        return n
    if x >= fib[k+1]:
        b = (n % x)*v % x or x
        if b > fib[k+1]:
            return n
        a = (n-b*y)//x
        if a < 1 or a > fib[k+1]:
            return n
        while k > 1 and a != b:
            if a > b:
                a, b = b, a-b
                x, y = x+y, x
            else:
                b -= a
                x += y
            k -= 1
        return y if k == 1 and a == b == 1 else n

    best = search(n, x+y, x, v, u-v, k-1, fib)
    if x == y:
        return best
    return min(best, search(n, x+y, y, u, v-u, k-1, fib))


def solve(n):
    fib = np.zeros(80, dtype=np.int64)
    fib[1] = 1
    for i in range(2, len(fib)):
        fib[i] = fib[i-1] + fib[i-2]
    for k in range(1, len(fib)-1):
        m = search(n, 1, 1, 0, 1, k, fib)
        if m < n:
            return m
    raise ValueError("no solution within search bound")


if __name__ == "__main__":
    print(solve(1000000000039))
