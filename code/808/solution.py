from math import sqrt

import numpy as np
from numba import njit


@njit
def solve(target):
    limit = int(sqrt(10**15-1))
    composite = np.zeros(limit//2+1, dtype=np.bool_)
    composite[0] = True
    for p in range(3, int(sqrt(limit))+1, 2):
        if not composite[p//2]:
            for j in range(p*p, limit+1, 2*p):
                composite[j//2] = True
    total = 0
    for p in range(3, limit+1, 2):
        if composite[p//2]:
            continue
        square = v = p*p
        rev = 0
        while v:
            rev = rev*10 + v%10
            v //= 10
        if rev == square or rev%10 not in (1, 9):
            continue
        q = int(sqrt(rev))
        if q*q == rev and not composite[q//2]:
            total += square
            target -= 1
            if not target:
                return total
    raise ValueError("Increase square bound")


if __name__ == "__main__":
    print(solve(50))
