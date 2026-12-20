import numpy as np
from numba import njit

MOD = 1_000_000_007


@njit
def solve(n):
    limit = min(n, 20_000_000)
    m = np.zeros(limit + 1, dtype=np.int32)
    m[1::2] = 1
    for p in range(3, limit + 1, 2):
        if m[p] != 1:
            continue
        for j in range(p, limit + 1, 2 * p):
            m[j] *= -p
        for j in range(p * p, limit + 1, 2 * p * p):
            m[j] = 0
    for j in range(1, limit + 1):
        value = int(m[j] > 0) - int(m[j] < 0)
        m[j] = m[j - 1] + (value if j % 4 == 1 else -value)

    size = n // (limit + 1)
    large = np.zeros(size + 1, dtype=np.int64)
    for i in range(size, 0, -1):
        x = n // i
        s = int(x**0.5)
        total = 1 + m[s] * (((s + 1) // 2) & 1)
        for j in range(1, s + 1, 2):
            q = x // j
            if j > 1:
                v = m[q] if q <= limit else large[i * j]
                total += v if j % 4 == 3 else -v
            total -= (m[j] - m[j - 1]) * (((q + 1) // 2) & 1)
        large[i] = total

    r = int(n**0.5)
    ans = 0
    for i in range(1, r + 1):
        q = n // i
        v = m[q] if q <= limit else large[i]
        t = (q % MOD) * (q % MOD + 1) // 2 % MOD
        ans += (m[i] - m[i - 1]) * (t * t % MOD)
        ans += (v - m[r]) % MOD * (i**3 % MOD) % MOD
    return ans % MOD


if __name__ == "__main__":
    print(solve(10**12))
