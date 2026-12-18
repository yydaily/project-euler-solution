from math import isqrt

import numpy as np

BLOCK = 1 << 16


def ceil_root(a):
    # Check the float estimate against the exact integer radicand.
    s = np.sqrt(a).astype(np.int64)
    return s + (s*s < a)


def solve(n):
    if n == 5:
        return 3  # (3,3), (3,4), (4,3)
    inner, outer = (n - 1)**2, n*n
    if n % 2:
        # Row zero has odd weight. An even row certifies impossibility.
        for start in range(1, n, BLOCK):
            x = np.arange(start, min(start + BLOCK, n), dtype=np.int64)
            width = ceil_root(outer - x*x) - ceil_root(inner - x*x)
            if np.any(width % 2 == 0):
                return 0
        raise ValueError("No parity obstruction")

    h = isqrt(inner // 2) + 1
    cells = odd = correction = previous = 0
    for start in range(h, n, BLOCK):
        end = min(start + BLOCK, n)
        x = np.arange(start, end, dtype=np.int64)
        square = x*x
        left = ceil_root(inner - square)
        right = ceil_root(outer - square)
        width = np.minimum(right, h) - left
        parity = (right - left) & 1
        # Low columns of degree two occur at overlaps of adjacent rows.
        overlap = np.empty_like(width)
        overlap[0] = previous
        overlap[1:] = np.minimum(right[1:], h) - left[:-1]
        previous = min(h, isqrt(outer - end*end - 1) + 1) - int(left[-1]) if end < n else 0
        repeated = overlap
        repeated[:-1] += overlap[1:]
        repeated[-1] += previous
        correction += int(((1 - 2*parity) * (2*repeated - width)).sum())
        cells += int(width.sum())
        odd += int(parity.sum())
    odd += 2*h - cells

    def sign(i):
        lo = isqrt(inner - i*i - 1) + 1 if i < n - 1 else 0
        return 1 - 2 * ((isqrt(outer - i*i - 1) + 1 - lo) & 1)

    # The tiny high/high corner has not been counted by symmetry.
    corner = 0
    i = h
    while i*i + h*h < outer:
        j = h
        while i*i + j*j < outer:
            corner += sign(i) * sign(j)
            j += 1
        i += 1
    return 2 * odd * (n - odd) + 2 * correction + corner


if __name__ == "__main__":
    print(sum(solve(2**i - i) for i in range(3, 32)))
