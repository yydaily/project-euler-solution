import numpy as np
from numba import njit


@njit
def solve(width, height, shapes, locations, holes):
    cells = width * height
    count = len(shapes)
    masks = np.zeros((count+1, cells), dtype=np.int64)
    start = 0
    for i in range(count+1):
        if i < count:
            start |= locations[i] << (5*i)
        shape = shapes[i] if i < count else 1
        for p in range(cells):
            if shape != 1 and ((shape & 10 and p%width == width-1) or
                               (shape & 12 and p+width >= cells)):
                continue
            for j in range(4):
                if shape >> j & 1:
                    masks[i, p] |= 1 << (p + j%2 + j//2*width)

    # Index single-bit masks by their distinct residues modulo 37.
    index = np.zeros(37, dtype=np.int64)
    for i in range(cells):
        index[(1 << i) % 37] = i
    start = (start << 10) | holes
    stack = [start]
    seen = {start}
    while stack:
        key = stack.pop()
        anchors = key >> 10
        free = (1 << (key & 31)) | (1 << ((key >> 5) & 31))
        occupied = free
        for i in range(count):
            occupied |= masks[i, (anchors >> (5*i)) & 31]

        for i in range(count+2):
            single = i >= count
            p = ((key >> (5*(i-count))) if single else (anchors >> (5*i))) & 31
            row = count if single else i
            old = masks[row, p]
            for delta in (-width, width, -1, 1):
                q = p + delta
                if q < 0 or q >= cells or (abs(delta) == 1 and p//width != q//width):
                    continue
                new = masks[row, q]
                if new == 0:
                    continue
                moved = anchors
                if single:
                    if new & occupied:
                        continue
                else:
                    if new & ~(old | free):
                        continue
                    moved += delta * (1 << (5*i))
                    other = i ^ 1
                    if other < count and shapes[other] == shapes[i]:
                        r = (anchors >> (5*other)) & 31
                        if (q < r) != (i < other):
                            moved += (r-q)*((1 << (5*i)) - (1 << (5*other)))
                empty = free ^ old ^ new
                low = empty & -empty
                state = (moved << 10) | index[low % 37] | (index[(empty-low) % 37] << 5)
                if state not in seen:
                    seen.add(state)
                    stack.append(state)
    return len(seen)


if __name__ == "__main__":
    # Bits of a 2 by 2 tile in row-major order, with equal shapes paired.
    print(solve(6, 5, (7, 7, 14, 14, 5, 5, 15, 3),
                (1, 4, 2, 22, 11, 16, 14, 26), 6 << 5))
