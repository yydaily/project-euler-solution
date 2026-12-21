import numpy as np
from numba import njit

MOD = 715827883


@njit
def triangle(x):
    x %= MOD
    return x * (x + 1) // 2 % MOD


@njit
def solve(n):
    r = int(n**0.5)
    h = n // (r + 1)
    counts = np.zeros(r + h + 1, dtype=np.int64)
    sums = np.zeros_like(counts)
    for i in range(1, r + h + 1):
        x = i if i <= r else n // (i-r)
        counts[i] = x - 1
        sums[i] = triangle(x) - 1

    answer = 0
    for p in range(2, r + 1):
        if counts[p] == counts[p-1]:
            continue
        c, s = counts[p-1], sums[p-1]
        # Large quotients n//i in descending order, then the small arguments.
        for i in range(1, min(h, n // (p*p)) + 1):
            j = i*p
            k = r+j if j <= h else n // j
            counts[r+i] -= counts[k] - c
            sums[r+i] = (sums[r+i] - p*(sums[k]-s)) % MOD
        for i in range(r, p*p - 1, -1):
            counts[i] -= counts[i//p] - c
            sums[i] = (sums[i] - p*(sums[i//p]-s)) % MOD

        x = n // p
        answer += (p-2)*triangle(x)
        x //= p
        while x:
            answer += (p-1)*triangle(x)
            x //= p
        answer %= MOD

    for i in range(1, h + 1):
        j = r+i
        k = j+1 if i < h else r
        weight = sums[j]-sums[k] - 2*(counts[j]-counts[k])
        answer = (answer + weight % MOD * triangle(i)) % MOD
    return answer % MOD


if __name__ == "__main__":
    print(solve(1000000000000))
