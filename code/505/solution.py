from numba import njit

MASK = (1 << 60)-1


@njit
def search(n, k, x, parent, low, high, left_first):
    if k >= n:
        return x
    even = (3*x+2*parent) & MASK
    odd = (2*x+3*parent) & MASK
    for offset in range(2):
        child = offset if left_first else 1-offset
        y = search(n, 2*k+child, odd if child else even, x,
                   MASK-high, MASK-low, not left_first)
        high = min(high, MASK-y)
        if high <= low:
            break
    return high


def solve(n):
    return search(n, 1, 1, 0, 0, MASK, False)


if __name__ == "__main__":
    print(solve(10**12))
