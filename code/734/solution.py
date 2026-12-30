from math import isqrt

import numpy as np

MOD = 1_000_000_007


def solve(n, k):
    if n < 3:
        return int(n == 2)
    odd = np.ones((n + 1) // 2, dtype=bool)
    odd[0] = False
    for p in range(3, isqrt(n) + 1, 2):
        if odd[p // 2]:
            odd[p*p // 2::p] = False

    size = 1 << (len(odd) - 1).bit_length()
    f = np.zeros(size, dtype=np.int64)
    f[:len(odd)] = odd
    f[1] += 1  # 2 and 3 both map to 1
    step = 1
    while step < size:
        block = f.reshape(-1, 2 * step)
        block[:, step:] += block[:, :step]
        step *= 2
    # Compute powers only for distinct counts present after the transform.
    used = np.zeros(int(f[-1]) + 1, dtype=bool)
    used[f] = True
    counts = np.flatnonzero(used)
    powers = np.empty(len(used), dtype=np.int64)
    powers[counts] = [pow(int(i), k, MOD) for i in counts]
    f = powers[f]
    step = 1
    while step < size:
        block = f.reshape(-1, 2 * step)
        block[:, step:] -= block[:, :step]
        step *= 2
    return int(f[:len(odd)][odd].sum() % MOD)


if __name__ == "__main__":
    print(solve(10**6, 999983))
