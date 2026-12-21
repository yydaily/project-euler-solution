from math import gcd, sqrt
import numpy as np
from numba import njit


@njit
def solve(n):
    sf = np.arange(n+1)
    for i in range(2, int(sqrt(n))+1):
        for j in range(i*i, n+1, i*i):
            sf[j] = sf[j//(i*i)]

    total = 0
    for u in range(1, n):
        if 4*u*u*u > n*n:
            break
        for v in range(u, n):
            high = n//(u+v)
            bound = high*u//(u+2*v)
            d = sf[u]*v
            if d > high*bound:
                break
            if gcd(u, v) != 1:
                continue
            for r in range((d+high-1)//high, bound+1):
                h = gcd(r, d)
                base = d//h * sf[r//h]
                if base > high:
                    continue
                low = (u+2*v)*r
                left = int(sqrt((low-1)//(u*base)))
                right = int(sqrt(high//base))
                if base % 2:
                    total += (right+r%2)//2 - (left+r%2)//2
                elif r % 2 == 0:
                    total += right-left
    return total


if __name__ == "__main__":
    print(solve(1000000))
