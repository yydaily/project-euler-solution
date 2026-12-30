import numpy as np
from numba import njit


@njit
def flatter(dx, dy, width, rise):
    # Compare dx/dy > width/rise without overflowing a cross product.
    if max(dx, width) <= 10**11:
        return dx * rise > width * dy
    if dx // dy != width // rise:
        return dx // dy > width // rise
    return (dx % dy) * rise > (width % rise) * dy


@njit
def count(peaks):
    n = len(peaks) // 2
    if n < 2:
        return 0
    x = np.zeros(n, np.int64)
    y = np.zeros(n, np.int32)
    start = np.zeros(n + 1, np.int32)
    visible = np.empty(8*n, np.int32)
    size = 0
    for i in range(1, n):
        up, down = peaks[2*i], peaks[2*i-1]
        x[i] = x[i-1] + up + down
        y[i] = y[i-1] + up - down
        j = i - 1
        # The first entry of every nonempty list is implicit.
        while j > 0:
            width, rise = x[i] - x[j], y[i] - y[j]
            if flatter(x[j]-x[j-1], y[j]-y[j-1], width, rise):
                j -= 1
            else:
                lo, hi = start[j], start[j+1]
                while lo < hi:
                    mid = (lo + hi) // 2
                    k = visible[mid]
                    if flatter(x[j]-x[k], y[j]-y[k], width, rise):
                        hi = mid
                    else:
                        lo = mid + 1
                if lo == start[j+1]:
                    break
                j = visible[lo]
            if size == len(visible):
                more = np.empty(2*size, np.int32)
                more[:size] = visible
                visible = more
            visible[size] = j
            size += 1
        start[i+1] = size
    return size + n - 1


def solve(n):
    limit = 90_000_000
    sieve = np.ones(limit//2, np.bool_)
    sieve[0] = False
    for p in range(3, int(limit**0.5)+1, 2):
        if sieve[p//2]:
            sieve[p*p//2::p] = False
    primes = np.empty(2*n, np.int32)
    primes[0] = 2
    primes[1:] = 2*np.flatnonzero(sieve)[:2*n-1] + 1
    del sieve
    return count(primes)


if __name__ == "__main__":
    print(solve(2_500_000))
