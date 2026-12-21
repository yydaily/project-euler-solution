import numpy as np
from numba import njit

MOD = 1234567891


@njit
def solve(n):
    # part[a,j] counts partitions of a into at most j positive parts.
    part = np.zeros((n+1, n//2+1), dtype=np.int32)
    part[0, 0] = 1
    lower = np.zeros(n+1, dtype=np.int64)
    prev = np.ones(n+1, dtype=np.int64)
    answer = 0
    for a in range(1, n):
        for j in range(1, min(a, n-a)+1):
            value = int(part[a, j-1]) + int(part[a-j, min(a-j, j)])
            part[a, j] = value % MOD

        even = odd = smaller = 0
        for b in range(n-a):
            smaller = (smaller + lower[b]) % MOD
            if b % 2 == 0:
                even = (even + prev[b]) % MOD
            else:
                odd = (odd + prev[b]) % MOD
            t = n-b
            compatible = (smaller + (odd if t % 2 else even)) % MOD
            answer = (answer + part[a, min(a, t-a)] * compatible) % MOD

        for b in range(n-a):
            lower[b] = (lower[b] + prev[b]) % MOD
            prev[b] = part[a, min(a, b-a)] if b > a else 0
    return answer


if __name__ == "__main__":
    print(solve(5000))
