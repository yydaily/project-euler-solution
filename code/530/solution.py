import numpy as np
from numba import njit


@njit
def pairs(x):
    root = int(x**0.5)
    total = 0
    for i in range(1, root+1):
        total += x//i
    return 2*total - root*root


@njit
def solve(n):
    root = int(n**0.5)
    bound = min(root, int(4*n**(1/3)+0.5))
    small = np.arange(bound+1, dtype=np.int64)
    for p in range(2, bound+1):
        if small[p] == p:
            for j in range(p, bound+1, p):
                small[j] -= small[j]//p
    for i in range(1, bound+1):
        small[i] += small[i-1]

    # large[x] is the totient prefix sum at floor(sqrt(n/x)).
    limit = n//((bound+1)**2)
    large = np.zeros(limit+1, dtype=np.int64)
    for x in range(limit, 0, -1):
        y = int((n//x)**0.5)
        value = y*(y+1)//2
        i = 2
        while i <= y:
            q = y//i
            end = y//q
            prefix = small[q] if q <= bound else large[x*i*i]
            value -= (end-i+1)*prefix
            i = end+1
        large[x] = value

    total = previous = 0
    d = 1
    while d <= root:
        x = n//(d*d)
        right = int((n//x)**0.5)
        current = small[right] if right <= bound else large[x]
        total += (current-previous)*pairs(x)
        previous = current
        d = right+1
    return total


if __name__ == "__main__":
    print(solve(10**15))
