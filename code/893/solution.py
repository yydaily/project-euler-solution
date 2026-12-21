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

    order = np.argsort(product)
    best = product.copy()
    total = 0
    for i in range(1, n + 1):
        value = product[i]
        for k in range(1, n + 1):
            a = order[k]
            cost = product[a]
            if 2*cost + 2 >= value:
                break
            if a < i:
                value = min(value, cost + 2 + best[i-a])
        best[i] = value
        total += value
    return total


if __name__ == "__main__":
    print(solve(10**6))
