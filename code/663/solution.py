import numpy as np
from numba import njit


@njit
def pull(tree, i):
    a, b = tree[2*i], tree[2*i+1]
    tree[i, 0] = a[0]+b[0]
    tree[i, 1] = max(a[1], a[0]+b[1])
    tree[i, 2] = max(b[2], b[0]+a[2])
    tree[i, 3] = max(a[3], b[3], a[2]+b[1])


@njit
def rebuild(tree, node, data, start, block):
    s = prefix = suffix = best = data[start]
    for j in range(start+1, min(len(data), start+block)):
        x = data[j]
        s += x
        prefix = max(prefix, s)
        suffix = max(x, suffix+x)
        best = max(best, suffix)
    tree[node, 0] = s
    tree[node, 1] = prefix
    tree[node, 2] = suffix
    tree[node, 3] = best


@njit
def solve(n, skip, end):
    data = np.zeros(n, np.int64)
    x, y, z = 0, 0, 1
    block = 64
    base = 1
    while base*block < n:
        base *= 2
    tree = np.zeros((2*base, 4), np.int64)
    tree[:, 1:] = -(1 << 60)
    total = 0
    for i in range(end):
        if i == skip:
            for j in range(0, n, block):
                rebuild(tree, base+j//block, data, j, block)
            for j in range(base-1, 0, -1):
                pull(tree, j)
        data[x] += 2*y-n+1
        if i >= skip:
            j = base+x//block
            rebuild(tree, j, data, x//block*block, block)
            while j > 1:
                j //= 2
                pull(tree, j)
            total += tree[1, 3]
        nxt = (x+y+z) % n
        x, y, z = z, nxt, (y+z+nxt) % n
    return total


if __name__ == "__main__":
    print(solve(10000003, 10000000, 10200000))
