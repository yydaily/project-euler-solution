import numpy as np
from numba import njit


@njit
def solve(n):
    if n == 0:
        return 0
    length, link, zero, one = np.zeros((4, 2*n+1), np.int32)
    last, size = 1, n+1
    rem = 0
    parity = np.zeros(n, np.int8)
    for i in range(n):
        parity[i] = parity[i//2] ^ (i & 1)
        rem += 9227465
        bit = parity[i]
        if rem >= 14930352:
            rem -= 14930352
            bit ^= 1
        edge = one if bit else zero
        p = last
        cur = i+2
        length[cur] = length[last]+1
        while p and not edge[p]:
            edge[p] = cur
            p = link[p]
        if not p:
            link[cur] = 1
        else:
            q = edge[p]
            if length[q] == length[p]+1:
                link[cur] = q
            else:
                size += 1
                clone = size
                length[clone] = length[p]+1
                link[clone] = link[q]
                zero[clone], one[clone] = zero[q], one[q]
                while p and edge[p] == q:
                    edge[p] = clone
                    p = link[p]
                link[q] = link[cur] = clone
        last = cur

    # Prefix states are 2..n+1. All subsequent states are clones.
    degree, occ = zero, one
    degree.fill(0)
    occ[1] = 0
    for i in range(2, size+1):
        degree[link[i]] += 1
        occ[i] = 1 if i <= n+1 else 0
    for i in range(2, size+1):
        v = i
        while v != 1 and degree[v] == 0:
            degree[v] = -1
            p = link[v]
            occ[p] += occ[v]
            degree[p] -= 1
            v = p

    best = degree[:n+1]
    best.fill(0)
    for v in range(2, size+1):
        best[occ[v]] = max(best[occ[v]], length[v])
    ans = longest = 0
    for i in range(n, 0, -1):
        longest = max(longest, best[i])
        ans += longest
    return ans


if __name__ == "__main__":
    print(solve(5000000))
