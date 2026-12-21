import numpy as np
from numba import njit


@njit
def floor_necklace(x, n, base):
    digits = np.empty(n, dtype=np.int64)
    while True:
        y = x
        for j in range(n-1, -1, -1):
            digits[j] = y % base
            y //= base
        period = 1
        for j in range(1, n):
            if digits[j] < digits[j-period]:
                # No completion sharing the earlier digits can be <= x.
                step = base**(n-j)
                x = x // step * step - 1
                break
            if digits[j] > digits[j-period]:
                period = j+1
        else:
            if n % period == 0:
                return x, period
            x -= 1


@njit
def key(x, n, base):
    limit = base**n
    place = limit // base
    y = best = x
    shift = 0
    period = n
    for i in range(1, n):
        y = (y % place)*base + y//place
        if y == x:
            period = i
            break
        if y < best:
            best, shift = y, i

    if x == limit-1:
        return limit*n
    if shift == 0:
        return best*n
    scale = base**shift
    if best % scale != scale-1:
        return best*n + period-shift
    if best == scale-1:
        return limit*n + n-shift

    # Place a window that begins with maximal digits in its actual block.
    offset = -shift
    if period == n:
        best = best-scale+1
    while offset < 0:
        best, length = floor_necklace(best-1, n, base)
        offset += length
    return best*n + offset


@njit
def solve(count):
    values = np.empty(count, dtype=np.int64)
    keys = np.empty(count, dtype=np.int64)
    x = 0
    for i in range(count):
        x = (920461*x + 800217387569) % 10**12
        keys[i] = key(x, 12, 10)
        values[i] = x % 1234567891
    answer = 0
    for rank, i in enumerate(np.argsort(keys)):
        answer = (answer + (rank+1)*values[i]) % 1234567891
    return answer


if __name__ == "__main__":
    print(solve(10000000))
