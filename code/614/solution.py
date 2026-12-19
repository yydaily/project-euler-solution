import numpy as np
from numba import njit

MOD = 10**9 + 7


@njit
def solve(n):
    values = np.zeros(n+1, np.int32)
    t = 0
    while t*(t+1)//2 <= n:
        values[t*(t+1)//2] = 1
        t += 1

    block = 256
    buf = np.zeros(block, np.int64)
    total = 0
    for lo in range(0, n+1, block):
        hi = min(n+1, lo+block)
        buf.fill(0)
        # Large square shifts read only completed blocks.
        k = 8
        while 4*k*k < hi:
            shift = 4*k*k
            sign = 1 if k % 2 else -1
            for j in range(max(0, shift-lo), hi-lo):
                buf[j] += sign*values[lo+j-shift]
            k += 1
        for i in range(lo, hi):
            acc = buf[i-lo]
            for k in range(1, 8):
                if 4*k*k <= i:
                    acc += (1 if k % 2 else -1)*values[i-4*k*k]
            values[i] = (values[i]+2*acc) % MOD
            total += values[i]
    return (total-1) % MOD


if __name__ == "__main__":
    print(solve(10**7))
