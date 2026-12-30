import numpy as np
from numba import njit

MOD = 1_000_000_007


@njit
def solve(n):
    limit = min(n, 20_000_000)
    odd = (limit+1)//2
    m = np.ones(odd+1, dtype=np.int32)
    m[0] = 0
    for p in range(3, int(limit**0.5)+1, 2):
        if m[(p+1)//2] != 1:
            continue
        for k in range((p+1)//2, odd+1, p):
            m[k] *= -p
        for k in range((p*p+1)//2, odd+1, p*p):
            m[k] = 0
    for k in range(1, odd+1):
        value = int(m[k] > 0) - int(m[k] < 0)
        # Any missing prime exceeds sqrt(limit) and occurs only once.
        if abs(m[k]) != 2*k-1:
            value = -value
        m[k] = m[k-1] + (value if k % 2 else -value)

    size = n // (limit + 1)
    large = np.zeros(size + 1, dtype=np.int64)
    for i in range(size, 0, -1):
        x = n // i
        s = int(x**0.5)
        count = (s+1) >> 1
        total = 1 + m[count]*(count & 1)
        for k in range(1, count+1):
            j = 2*k-1
            q = x // j
            pos = (q+1) >> 1
            if k > 1:
                v = m[pos] if q <= limit else large[i*j]
                total += -v if k & 1 else v
            total -= (m[k]-m[k-1])*(pos & 1)
        large[i] = total

    r = int(n**0.5)
    ans = 0
    for i in range(1, r + 1):
        q = n // i
        v = m[(q+1)//2] if q <= limit else large[i]
        t = (q % MOD) * (q % MOD + 1) // 2 % MOD
        ans += (m[(i+1)//2] - m[i//2]) * (t * t % MOD)
        ans += (v - m[(r+1)//2]) % MOD * (i**3 % MOD) % MOD
    return ans % MOD


if __name__ == "__main__":
    print(solve(10**12))
