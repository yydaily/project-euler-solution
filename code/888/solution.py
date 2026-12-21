import numpy as np
from numba import njit

MOD = 912491249
START = 323
PERIOD = 2 * 79 * 70


@njit
def grundy():
    end = 2 * (START + PERIOD)
    g = np.zeros(end, np.int32)
    seen = np.zeros(16, np.int32)
    for i in range(1, end):
        for d in (1, 2, 4, 9):
            if i >= d:
                seen[g[i-d]] = i
        for j in range(1, i // 2 + 1):
            seen[g[j] ^ g[i-j]] = i
        x = 0
        while x < 16 and seen[x] == i:
            x += 1
        assert x < 16
        g[i] = x
        if i >= START + PERIOD:
            assert g[i] == g[i-PERIOD]
    return g


def solve(n, m):
    g = grundy()
    count = [0] * 16
    for i in range(1, min(n + 1, START + PERIOD)):
        count[g[i]] += 1 if i < START else 1 + (n - i) // PERIOD

    scale = 16
    for j in range(1, m + 1):
        scale = scale * j % MOD
    total = 0
    for mask in range(16):
        bias = sum(c * (-1)**bin(mask & x).count("1") for x, c in enumerate(count))
        prev, cur = 0, 1
        for j in range(m):
            prev, cur = cur, (bias * cur + j * (n + j - 1) * prev) % MOD
        total += cur
    return total * pow(scale, -1, MOD) % MOD


if __name__ == "__main__":
    print(solve(12491249, 1249))
