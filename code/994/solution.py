import numpy as np
from numba import njit

MOD = 1000000007


@njit
def tri(n):
    x = n % MOD
    return x * (x + 1) // 2 % MOD


@njit
def squares(n):
    return tri(n) * (2 * (n % MOD) + 1) % MOD * 333333336 % MOD


@njit
def solve(m, n, bound=15000000):
    # Store the three moments together at each quotient endpoint.
    b = min(bound, max(m, n))
    offsets = (b, b + m // (b + 1))
    table = np.zeros((offsets[1] + n // (b + 1) + 1, 3), np.int32)
    for i in range(1, b + 1):
        table[i, 0] = i
    for p in range(2, b + 1):
        if table[p, 0] == p:
            for j in range(p, b + 1, p):
                table[j, 0] -= table[j, 0] // p
    for i in range(1, b + 1):
        term = np.int64(table[i, 0])
        for k in range(3):
            table[i, k] = (table[i-1, k] + term) % MOD
            term = term * i % MOD

    for base, offset in ((m, offsets[0]), (n, offsets[1])):
        for i in range(base // (b + 1), 0, -1):
            t = base // i
            a, c, e = tri(t), squares(t), tri(t)**2 % MOD
            left, prev1, prev2 = 2, 1, 1
            while left <= t:
                q = t // left
                r = t // q
                idx = q if q <= b else offset + i * left
                s1, s2 = tri(r), squares(r)
                a = (a - (r - left + 1) % MOD * table[idx, 0]) % MOD
                c = (c - (s1 - prev1) * table[idx, 1]) % MOD
                e = (e - (s2 - prev2) * table[idx, 2]) % MOD
                left, prev1, prev2 = r + 1, s1, s2
            table[offset+i, 0] = a
            table[offset+i, 1] = c
            table[offset+i, 2] = e

    x = (m % MOD) * tri(m - 1) % MOD - squares(m - 1)
    y = (n % MOD) * tri(n - 1) % MOD - squares(n - 1)
    ans = (x * y + x * tri(n-1) + y * tri(m-1)) % MOD
    prev = 0
    left = 1
    while left <= min(m, n):
        u, v = m // left, n // left
        r = min(m // u, n // v)
        idx = r
        if r > b:
            idx = offsets[0] + u if r == m // u else offsets[1] + v
        a, c = m % MOD * (u % MOD) % MOD, n % MOD * (v % MOD) % MOD
        d, e = tri(u), tri(v)
        ans -= a * c % MOD * (table[idx, 0] - table[prev, 0])
        ans += (a * e + c * d) % MOD * (table[idx, 1] - table[prev, 1])
        ans -= d * e % MOD * (table[idx, 2] - table[prev, 2])
        ans %= MOD
        left, prev = r + 1, idx
    return ans


if __name__ == "__main__":
    print(solve(123400000000, 234500000000))
