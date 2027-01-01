import numpy as np
from numba import njit

MOD = 1234567891


@njit
def solve(n):
    width = n//3
    history = np.zeros(width*(width+1)//2, dtype=np.int32)
    full = np.zeros(n//2+1, dtype=np.int64)
    full[0] = 1
    part = np.zeros(n//2+1, dtype=np.int64)
    lower = np.zeros(n+1, dtype=np.int64)
    prev = np.ones(n+1, dtype=np.int64)
    answer = 0
    for a in range(1, n):
        for j in range(1, min(a, n-a)+1):
            # Column j reads the entry from j rows ago before replacing it.
            slot = j*(j-1)//2 + a%j
            older = full[a-j] if a < 2*j else history[slot]
            part[j] = (part[j-1]+older) % MOD
            if a+2*j <= n:
                history[slot] = part[j]
        if 2*a <= n:
            full[a] = part[a]

        even = odd = smaller = 0
        for b in range(n-a):
            smaller = (smaller + lower[b]) % MOD
            if b % 2 == 0:
                even = (even + prev[b]) % MOD
            else:
                odd = (odd + prev[b]) % MOD
            t = n-b
            compatible = (smaller + (odd if t % 2 else even)) % MOD
            answer = (answer + part[min(a, t-a)] * compatible) % MOD
            lower[b] = (lower[b] + prev[b]) % MOD
            prev[b] = part[min(a, b-a)] if b > a else 0
    return answer


if __name__ == "__main__":
    print(solve(5000))
