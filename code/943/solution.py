import numpy as np
from numba import njit


@njit
def emit(a, b, depth, mask, symbol, left, cache):
    if depth == 0:
        return 1, a if symbol == 0 else b, 0
    flag = 1 << (depth-1)
    key = 4*flag + 2*mask + symbol
    if key < len(cache) and 0 < cache[key, 0] <= left:
        return cache[key, 0], cache[key, 1], cache[key, 2]

    child = 1 if mask & flag else 0
    state = mask & (flag-1)
    length = total = 0
    start = state
    count = a if symbol == 0 else b
    done = 0
    while done < count:
        size, value, state = emit(a, b, depth-1, state, child, left-length, cache)
        length += size
        total += value
        if length == left:
            return length, total, 0
        done += 1
        if state == start and done < count:
            copies = min(count // done, left // length)
            done *= copies
            length *= copies
            total *= copies
            if length == left:
                return length, total, 0
    state |= (1-child)*flag
    if key < len(cache):
        cache[key, 0] = length
        cache[key, 1] = total
        cache[key, 2] = state
    return length, total, state


@njit
def prefix(a, b, n):
    depth = 0
    while (1 << depth) < n:
        depth += 1
    budget, cap = n, 0
    while budget >= a+b:
        cap += 1
        budget //= a+b
    cache = np.zeros((4 << cap, 3), dtype=np.int64)
    return emit(a, b, depth, 0, 0, n, cache)[1]


@njit
def solve(limit, n):
    total = 0
    for a in range(2, limit+1):
        for b in range(2, limit+1):
            if a != b:
                total = (total + prefix(a, b, n)) % 2233222333
    return total


if __name__ == "__main__":
    print(solve(223, 22332223332233))
