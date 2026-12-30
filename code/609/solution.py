import numpy as np
from numba import njit

MOD = 10**9 + 7


@njit
def is_prime(composite, x):
    return x == 2 or (x % 2 == 1 and
                      (composite[x >> 7] & (1 << ((x >> 1) & 63))) == 0)


@njit
def solve(n):
    # One bit per odd number. Bit zero stands for 1.
    composite = np.zeros((n >> 7)+1, np.int64)
    composite[0] = 1
    for p in range(3, int(n**0.5)+1, 2):
        if is_prime(composite, p):
            for i in range(p*p, n+1, 2*p):
                composite[i >> 7] |= 1 << ((i >> 1) & 63)

    counts = np.zeros(32, np.int64)
    chain = np.zeros(32, np.int32)
    nonprime = np.zeros(32, np.int32)
    first, end = 2, 3
    while first <= n:
        while end <= n and not is_prime(composite, end):
            end += 2
        gap = min(end, n+1)-first-1

        # pi(x) only changes when x advances to a prime.
        j = 0
        while True:
            chain[j] += 1
            nonprime[j] = not is_prime(composite, chain[j])
            if nonprime[j]:
                break
            j += 1

        j, k = 0, 0
        while chain[j]:
            k += nonprime[j]
            counts[k] += 1
            counts[k+1] += gap
            j += 1
        first, end = end, end+2

    product = 1
    for c in counts:
        if c > 0:
            product = product*(c % MOD) % MOD
    return product


if __name__ == "__main__":
    print(solve(10**8))
