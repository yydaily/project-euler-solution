import numpy as np
from numba import njit

MOD = 1_000_000_007


@njit
def scaled_total(n):
    root = int(n**0.5)
    small = np.zeros(root+1, np.bool_)
    for p in range(2, root+1):
        if not small[p]:
            small[p*p::p] = True

    # Scale each divisor probability by 12 to keep pair weights integral.
    choices = np.zeros(10, np.int64)
    weight = np.zeros((10, 10), np.int64)
    for a in range(1, 10):
        for u in range(1, a+1):
            choices[a] += int(a % u == 0)
    for a in range(1, 10):
        for b in range(1, 10):
            for u in range(2, a+1):
                for v in range(1, u):
                    if a % u == 0 and b % v == 0:
                        weight[a, b] += 144//(choices[a]*choices[b])

    size = max(65536, root)
    composite = np.empty(size, np.bool_)
    right = np.zeros(10, np.int64)
    scaled = 0
    for high in range(n, 2, -size):
        low = max(2, high-size)
        length = high-low
        composite[:length] = False
        for p in range(2, root+1):
            if p*p >= high:
                break
            if not small[p]:
                start = max(p*p-low, (-low) % p)
                composite[start:length:p] = True
        for k in range(length-1, -1, -1):
            if composite[k]:
                continue
            x = low+k
            while x:
                d = x % 10
                x //= 10
                if d:
                    for b in range(1, 10):
                        scaled += weight[d, b]*right[b]
                    right[d] += 1
    ways = 1
    for d in range(1, 10):
        value, count = choices[d], right[d]
        while count:
            if count % 2:
                ways = ways*value % MOD
            value = value*value % MOD
            count //= 2
    return (scaled % MOD)*ways % MOD


def solve(n):
    return scaled_total(n)*pow(144, -1, MOD) % MOD


if __name__ == "__main__":
    print(solve(10**8))
