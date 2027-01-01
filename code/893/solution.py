import numpy as np
from numba import njit


@njit
def solve(n):
    digits = (6, 2, 5, 5, 4, 5, 6, 3, 7, 6)
    product = np.zeros(n + 1, np.int32)
    for i in range(1, n + 1):
        product[i] = product[i // 10] + digits[i % 10]
    for i in range(2, n // 2 + 1):
        for j in range(2, min(i, n // i) + 1):
            product[i*j] = min(product[i*j], product[i] + product[j] + 2)

    largest = int(product.max())
    start = np.zeros(largest+2, np.int32)
    for i in range(1, n+1):
        c = product[i]
        if 2*c+2 < largest:
            start[c+1] += 1
    for i in range(1, len(start)):
        start[i] += start[i-1]
    order = np.empty(start[-1], np.int32)
    end = start.copy()
    total = 0
    for i in range(1, n+1):
        value = int(product[i])
        c = 2
        while 2*c+2 < value:
            for k in range(start[c], end[c]):
                value = min(value, c+2+product[i-order[k]])
            c += 1
        if value == product[i] and 2*value+2 < largest:
            order[end[value]] = i
            end[value] += 1
        product[i] = value
        total += value
    return total


if __name__ == "__main__":
    print(solve(10**6))
