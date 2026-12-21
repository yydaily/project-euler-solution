import numpy as np
from numba import njit


@njit
def solve(limit):
    spf = np.zeros(limit+1, dtype=np.int32)
    for p in range(3, limit+1, 2):
        if spf[p] == 0:
            for j in range(p, limit+1, 2*p):
                if spf[j] == 0:
                    spf[j] = p

    odd = np.empty(256, dtype=np.int64)
    odd[0] = 1
    total = 0
    for n in range(3, limit+1):
        used = 1
        for side in range(2):
            x = n-side
            while x % 2 == 0:
                x //= 2
            while x > 1:
                p, power, size = spf[x], 1, used
                while x % p == 0:
                    x //= p
                    power *= p
                    if used+size > len(odd):
                        odd = np.concatenate((odd, odd))
                    for i in range(size):
                        odd[used] = odd[i]*power
                        used += 1
        product = n*(n-1)
        for i in range(used):
            d = odd[i]
            total += max(d, product//d)-n
    return total


if __name__ == "__main__":
    print(solve(1234567))
