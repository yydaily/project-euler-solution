from numba import njit
from numba.typed import Dict
from numba.core import types


@njit
def visit(n, reach, row, cols, left, right, history, memo):
    # The queue contains the last reach columns, four bits per queen.
    cache = reach <= 6 and row >= reach
    key = (history << 4) | row
    if cache and key in memo:
        return memo[key]

    free = ((1 << n)-1) & ~(cols | left | right)
    if row == n-1:
        total = 0
        while free:
            total += 1
            free &= free-1
        return total

    if row >= reach:
        expired = 1 << ((history >> (4*reach-4)) & 15)
        cols ^= expired
        left ^= expired << reach
        right ^= expired >> reach

    shifted = (history << 4) & ((1 << (4*reach))-1)
    total = 0
    while free:
        bit = free & -free
        free -= bit
        col = 0
        while (1 << col) != bit:
            col += 1
        total += visit(n, reach, row+1, cols | bit, (left | bit) << 1,
                       (right | bit) >> 1, shifted | col, memo)
    if cache:
        memo[key] = total
    return total


@njit
def solve(n):
    total = n**n
    for reach in range(1, n):
        memo = Dict.empty(types.int64, types.int64)
        for col in range((n+1)//2):
            bit = 1 << col
            copies = 1 if 2*col == n-1 else 2
            total += copies*visit(n, reach, 1, bit, bit << 1, bit >> 1, col, memo)
    return total


if __name__ == "__main__":
    print(solve(14))
