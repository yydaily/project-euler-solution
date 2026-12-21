import numpy as np
from numba import njit


@njit
def count(ban, length, i, used, need):
    if i >= length - 1 or i >= 6:
        return int(need % 7 == 0)
    w = 10**i % 7
    total = 0
    for x in range(10):
        if used >> (10*i+x) & 1:
            continue
        blocked = used | ban[i, x]
        if i + 6 >= length - 1:
            total += count(ban, length, i+1, blocked, need-w*x)
        else:
            for y in range(x, 10):
                if used >> (10*i+y) & 1:
                    continue
                ways = 1 if x == y else 2
                total += ways * count(ban, length, i+1, blocked | ban[i, y],
                                      need-w*(x+y))
    return total


@njit
def solve(digits):
    total = 0
    for r in range(1, 7):
        ban = np.zeros((6, 10), dtype=np.int64)
        for i in range(6):
            for x in range(10):
                for j in range(6):
                    for y in range(10):
                        if (r + (y-x)*(10**i - 10**j)) % 7 == 0:
                            ban[i, x] |= 1 << (10*j+y)
        for length in range(1, digits+1):
            top = (length-1) % 6
            for x in range(1, 10):
                # Zero cannot move to the leading position.
                used = ban[top, x] & ~((1 << 60) // 1023)
                total += count(ban, length, 0, used, r-x*(10**top % 7))
    return total


if __name__ == "__main__":
    print(solve(13))
