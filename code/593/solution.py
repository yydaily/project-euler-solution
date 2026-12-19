import numpy as np
from numba import njit


@njit
def power(p, k):
    base = p % 10007
    if base == 0:
        return 0
    k %= 10006
    value = 1
    while k:
        if k & 1:
            value = value*base % 10007
        base = base*base % 10007
        k >>= 1
    return value


@njit
def twice_sum(n, width):
    limit = 18*n + 100
    composite = np.zeros(limit//2, np.bool_)
    for p in range(3, int(limit**0.5)+1, 2):
        if not composite[p//2]:
            for j in range(p*p//2, len(composite), p):
                composite[j] = True

    prefix = np.zeros(n//10000+2, np.int32)
    window = np.zeros(width, np.int32)
    freq = np.zeros(20013, np.int32)
    rank = (width-1)//2
    median = below = total = 0
    p = 2
    for k in range(1, n+1):
        if k > 1:
            p = 3 if k == 2 else p+2
            while p < limit and composite[p//2]:
                p += 2
            assert p < limit
        value = power(p, k)
        if k < len(prefix):
            prefix[k] = value
        value += prefix[k//10000+1]
        slot = (k-1) % width
        if k > width:
            old = window[slot]
            freq[old] -= 1
            below -= old < median
        window[slot] = value
        freq[value] += 1
        below += value < median
        if k < width:
            continue
        while below > rank:
            median -= 1
            below -= freq[median]
        while below + freq[median] <= rank:
            below += freq[median]
            median += 1
        upper = median
        if width % 2 == 0 and below + freq[median] == rank+1:
            upper += 1
            while not freq[upper]:
                upper += 1
        total += median + upper
    return total


if __name__ == "__main__":
    print(f"{twice_sum(10**7, 10**5)/2:.1f}")
