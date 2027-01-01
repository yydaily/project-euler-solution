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

    prev = np.empty(256, dtype=np.int64)
    odd = np.empty_like(prev)
    prev[0] = odd[0] = 1
    count, prev_scale = 1, 2
    total = 0
    for n in range(3, limit+1):
        x, scale, used = n, 1, 1
        while x % 2 == 0:
            x //= 2
            scale *= 2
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

        # Reversing each divisor list complements every prime exponent.
        for i in range(count):
            a = prev[i]
            b = prev[count-1-i]*scale*prev_scale
            for j in range(used):
                total += max(a*odd[j], b*odd[used-1-j])-n
        prev, odd = odd, prev
        count, prev_scale = used, scale
    return total


if __name__ == "__main__":
    print(solve(1234567))
