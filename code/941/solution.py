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
    mod = 1234567891
    high = np.empty(count, dtype=np.int16)
    data = np.empty(count, dtype=np.int64)
    ends = np.zeros(4096, dtype=np.int64)
    x = 0
    for i in range(count):
        x = (920461*x + 800217387569) % 10**12
        order = key(x, 12, 10)
        high[i] = order >> 32
        data[i] = ((order & 0xffffffff) << 31) | (x % mod)
        ends[high[i]] += 1

    # Partition by the top 12 bits in place.
    tmp = np.empty(ends.max(), dtype=np.int64)
    pos = np.empty_like(ends)
    start = 0
    for b in range(len(ends)):
        pos[b] = start
        start += ends[b]
        ends[b] = start
    for b in range(len(ends)):
        while pos[b] < ends[b]:
            i = pos[b]
            dest = high[i]
            j = pos[dest]
            pos[dest] += 1
            high[i], high[j] = high[j], high[i]
            data[i], data[j] = data[j], data[i]

    # Sort each bucket by the other 32 bits, preserving the value in the low bits.
    freq = np.empty(256, dtype=np.int64)
    answer = start = 0
    for end in ends:
        if end == start:
            continue
        src, dst = data[start:end], tmp[:end-start]
        for shift in range(31, 63, 8):
            freq.fill(0)
            for v in src:
                freq[(v >> shift) & 255] += 1
            offset = 0
            for j in range(256):
                size = freq[j]
                freq[j] = offset
                offset += size
            for v in src:
                j = (v >> shift) & 255
                dst[freq[j]] = v
                freq[j] += 1
            src, dst = dst, src
        for i in range(start, end):
            answer = (answer + (i+1)*(data[i] & 0x7fffffff)) % mod
        start = end
    return answer


if __name__ == "__main__":
    print(solve(10000000))
