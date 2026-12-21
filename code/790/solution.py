import numpy as np
from numba import njit

SIDE = 50515093


@njit
def sweep(ys, events, order):
    base = 1
    while base < len(ys)-1:
        base *= 2
    counts = np.zeros((2*base, 12), dtype=np.int32)
    shift = np.zeros(2*base, dtype=np.int32)
    for i in range(len(ys)-1):
        counts[base+i, 0] = ys[i+1]-ys[i]
    for i in range(base-1, 0, -1):
        counts[i, 0] = counts[2*i, 0] + counts[2*i+1, 0]

    total = prev = 0
    for idx in order:
        x, low, high, delta = events[idx]
        for k in range(12):
            total += (x-prev)*counts[1, k]*((k+shift[1]+11) % 12 + 1)
        prev = x
        left, right = base+low, base+high
        while left < right:
            if left % 2:
                shift[left] = (shift[left]+delta) % 12
                left += 1
            if right % 2:
                right -= 1
                shift[right] = (shift[right]+delta) % 12
            left //= 2
            right //= 2
        # Each histogram excludes the node's own shift.
        a, b = (base+low)//2, (base+high-1)//2
        while a:
            for i in range(1 + int(a != b)):
                node = a if i == 0 else b
                u, v = 2*node, 2*node+1
                for k in range(12):
                    counts[node, k] = (counts[u, (k-shift[u]) % 12] +
                                       counts[v, (k-shift[v]) % 12])
            a //= 2
            b //= 2
    return total + (SIDE-prev)*12*SIDE


def solve(t):
    s = 290797
    events = np.empty((2*t, 4), dtype=np.int64)
    for i in range(t):
        coords = []
        for _ in range(4):
            coords.append(s)
            s = s*s % SIDE
        x, end = sorted(coords[:2])
        low, high = sorted(coords[2:])
        events[2*i] = x, low, high+1, 1
        events[2*i+1] = end+1, low, high+1, 11
    ys = np.unique(np.append(events[:, 1:3], [0, SIDE]))
    events[:, 1:3] = np.searchsorted(ys, events[:, 1:3])
    return sweep(ys, events, np.argsort(events[:, 0]))


if __name__ == "__main__":
    print(solve(100000))
