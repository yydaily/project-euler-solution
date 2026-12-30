import numpy as np
from numba import njit

MOD = 10**9 + 7


@njit
def solve(n):
    limit = n//4
    values = np.zeros(limit+1, np.int32)
    block = 256
    buf = np.zeros(block, np.int64)
    for lo in range(0, limit+1, block):
        hi = min(limit+1, lo+block)
        buf.fill(0)
        # Large square shifts read only completed blocks.
        k = 16
        while k*k < hi:
            shift = k*k
            sign = 1 if k % 2 else -1
            for j in range(max(0, shift-lo), hi-lo):
                buf[j] += sign*values[lo+j-shift]
            k += 1
        for i in range(lo, hi):
            acc = buf[i-lo]
            for k in range(1, 16):
                if k*k <= i:
                    acc += (1 if k % 2 else -1)*values[i-k*k]
            values[i] = (1+2*acc) % MOD

    # Each triangular number shifts the prefix series by its own degree.
    total = 0
    t = 0
    while t*(t+1)//2 <= n:
        total += values[(n-t*(t+1)//2)//4]
        t += 1
    return (total-1) % MOD


if __name__ == "__main__":
    print(solve(10**7))
