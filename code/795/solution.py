import numpy as np
from numba import njit


@njit
def solve(n):
    limit = n//2
    root = int(n**0.5)
    composite = np.zeros(root+1, dtype=np.bool_)
    for p in range(2, root+1):
        if not composite[p]:
            composite[p*p::p] = True

    size = max(8192, root)
    weight = np.empty(size, dtype=np.int64)
    rest = np.empty(size, dtype=np.int32)
    odd = (n+1)//2
    total = -odd*odd
    for start in range(1, limit+1, size):
        length = min(size, limit+1-start)
        for k in range(length):
            weight[k] = rest[k] = 2*(start+k)
        for p in range(2, root+1):
            if composite[p]:
                continue
            step = 1 if p == 2 else p
            for k in range((-start) % step, length, step):
                value = weight[k] - weight[k]//p
                x = rest[k]//p
                # Each pair of copies of p contributes one p to the root.
                while x % p == 0:
                    value *= p
                    x //= p
                    if x % p:
                        break
                    x //= p
                weight[k], rest[k] = value, x
        for k in range(length):
            value = weight[k]
            if rest[k] > 1:
                value -= value//rest[k]
            count = limit//(start+k)
            total += value*(count*(count+1)//2)
    return total


if __name__ == "__main__":
    print(solve(12345678))
