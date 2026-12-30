import numpy as np
from numba import njit

MOD = 10**9 + 7


@njit
def walsh(values):
    step = 1
    while step < len(values):
        for i in range(0, len(values), 2*step):
            for j in range(i, i+step):
                x, y = values[j], values[j+step]
                values[j], values[j+step] = x+y, x-y
        step *= 2


@njit
def power(x, k):
    value = 1
    while k:
        if k & 1:
            value = value*x % MOD
        x = x*x % MOD
        k >>= 1
    return value


@njit
def solve(n, k):
    width = 2
    while width*width < n:
        width *= 2
    first = np.zeros(width, dtype=np.int64)
    first[0] = (n-1)//2
    composite = np.zeros(n//2, dtype=np.bool_)
    index = 1
    for p in range(3, n, 2):
        if composite[p//2]:
            continue
        index += 1
        if p*p >= n:
            continue
        # A composite pile always belongs to the first row.
        for i in range(p*p//2, len(composite), p):
            if not composite[i]:
                composite[i] = True
                first[index] += 1
    for j in range(1, min(width, index+1)):
        first[j] += 1  # pile 1 and the odd primes

    rows = 1
    while rows*width <= index:
        rows *= 2
    walsh(first)
    total = 0
    if rows == 1:
        for x in first:
            total += power(x, k)
    else:
        last, used = index//width, index%width+1
        column = np.zeros(rows, dtype=np.int64)
        column[0] = first[0]
        column[1:last] = width
        column[last] = used
        walsh(column)
        for x in column:
            total += power(x, k)

        # In every other column only the first and last occupied rows contribute.
        tail = np.zeros(width, dtype=np.int64)
        tail[:used] = 1
        walsh(tail)
        for j in range(1, width):
            total += (rows//2)*(power(first[j]+tail[j], k)+power(first[j]-tail[j], k))

    size = rows*width
    total %= MOD
    while size > 1:
        total = (total + total % 2 * MOD)//2
        size //= 2
    return total


if __name__ == "__main__":
    print(solve(10**7, 10**7))
