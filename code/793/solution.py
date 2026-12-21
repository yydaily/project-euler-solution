import numpy as np
from numba import njit


@njit
def solve(n):
    a = np.empty(n, dtype=np.int64)
    a[0] = 290797
    for i in range(1, n):
        a[i] = a[i-1]*a[i-1] % 50515093
    a.sort()
    rank = (n*(n-1)//2+1)//2
    low, high = a[0]*a[1], a[-2]*a[-1]
    while low < high:
        mid = (low+high)//2
        count, j = 0, n-1
        for i in range(n):
            if i >= j:
                break
            while j > i and a[i]*a[j] > mid:
                j -= 1
            count += j-i
        if count >= rank:
            high = mid
        else:
            low = mid+1
    return low


if __name__ == "__main__":
    print(solve(1000003))
