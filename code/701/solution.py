import numpy as np
from numba import njit


@njit
def solve(w, h):
    # A key has 3 bits per frontier label, then 6 per component size.
    states = {0: 1}
    labels = np.zeros(w, np.int64)
    size = np.zeros(9, np.int64)
    rename = np.zeros(9, np.int64)
    for cell in range(w*h):
        col = cell % w
        new = {0: 0}
        for key, count in states.items():
            best = key & 63
            data = key >> 6
            for i in range(w):
                labels[i] = data & 7
                data >>= 3
            for i in range(1, 6):
                size[i] = data & 63
                data >>= 6
            up = labels[col]
            left = labels[col-1] if col else 0
            # On the last row the previous cell has no future neighbor.
            if cell >= w*(h-1) and col:
                labels[col-1] = 0
            for black in range(2):
                labels[col] = 0
                if black:
                    a = up or left or 8
                    if a == 8:
                        size[a] = 0
                    if left and up and left != up:
                        size[a] += size[left]
                        for i in range(w):
                            if labels[i] == left:
                                labels[i] = a
                    labels[col] = a
                    size[a] += 1
                    best = max(best, size[a])

                if cell+1 == w*h:
                    labels[col] = 0
                # Assign labels in order of first appearance.
                rename[:] = 0
                used = 0
                code = best
                for i in range(w):
                    a = labels[i]
                    if a and not rename[a]:
                        code |= size[a] << (6+3*w+6*used)
                        used += 1
                        rename[a] = used
                    code |= rename[a] << (6+3*i)
                new[code] = new.get(code, 0)+count
        states = new
    total = 0
    for key, count in states.items():
        total += (key & 63)*count
    return total/(1 << (w*h))


if __name__ == "__main__":
    print(f"{solve(7, 7):.8f}")
