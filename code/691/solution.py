import numpy as np
from numba import njit


@njit
def solve(n):
    length, link, occ, zero, one = np.zeros((5, 2*n+1), np.int32)
    last = size = 1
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
        size += 1
        cur = size
        length[cur] = length[last]+1
        occ[cur] = 1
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

    # Reuse the transitions for child counts and a leaf queue.
    zero.fill(0)
    best = np.zeros(n+1, np.int32)
    for i in range(2, size+1):
        zero[link[i]] += 1
    tail = 0
    for i in range(2, size+1):
        if not zero[i]:
            one[tail] = i
            tail += 1
    head = 0
    while head < tail:
        v = one[head]
        head += 1
        p = link[v]
        best[occ[v]] = max(best[occ[v]], length[v])
        occ[p] += occ[v]
        zero[p] -= 1
        if not zero[p] and p != 1:
            one[tail] = p
            tail += 1
    ans = longest = 0
    for i in range(n, 0, -1):
        longest = max(longest, best[i])
        ans += longest
    return ans


if __name__ == "__main__":
    print(solve(5000000))
