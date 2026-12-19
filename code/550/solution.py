import numpy as np
from numba import njit

MOD = 987654321


@njit
def distribution(n):
    omega = np.zeros(n+1, dtype=np.uint8)
    for p in range(2, n+1):
        if omega[p]:
            continue
        power = p
        while power <= n:
            for j in range(power, n+1, power):
                omega[j] += 1
            power *= p
    freq = np.zeros(24, dtype=np.int64)
    for i in range(2, n+1):
        freq[omega[i]] += 1
    return freq


def solve(n, k):
    freq = distribution(n)
    grundy = []
    counts = [0]*64
    for count in freq[1:]:
        reachable = {a ^ b for a in grundy for b in grundy}
        g = 0
        while g in reachable:
            g += 1
        grundy.append(g)
        counts[g] += int(count)

    # Only the zero coefficient of the inverse Walsh transform is needed.
    step = 1
    while step < len(counts):
        for i in range(0, len(counts), 2*step):
            for j in range(i, i+step):
                x, y = counts[j], counts[j+step]
                counts[j], counts[j+step] = x+y, x-y
        step *= 2
    losing = sum(pow(x, k, MOD) for x in counts) * pow(64, -1, MOD)
    return (pow(n-1, k, MOD)-losing) % MOD


if __name__ == "__main__":
    print(solve(10**7, 10**12))
