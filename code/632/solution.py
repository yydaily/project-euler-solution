import numpy as np
from numba import njit

MOD = 10**9+7


@njit
def counts(limit):
    # Low bits count distinct primes. Bit 4 flags a squared divisor.
    flags = np.zeros(limit+1, np.uint8)
    for p in range(2, limit+1):
        if flags[p] == 0:
            for j in range(p, limit+1, p):
                flags[j] += 1
            for j in range(p*p, limit+1, p*p):
                flags[j] |= 16

    n = limit*limit
    c = np.zeros(16, np.int64)
    for d in range(1, limit+1):
        k = flags[d]
        if k < 16:
            c[k] += n//(d*d)
    for j in range(15, 0, -1):
        choose = 1
        for i in range(j-1, -1, -1):
            choose = choose*(i+1)//(j-i)
            c[i] -= choose*c[j]
    return c


if __name__ == "__main__":
    product = 1
    for v in counts(10**8):
        if v:
            product = product*int(v) % MOD
    print(product)
