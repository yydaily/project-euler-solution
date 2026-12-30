import numpy as np
from numba import njit

MOD = 987654321


@njit
def distribution(n):
    # Index i represents the odd part 2*i+1.
    omega = np.zeros((n+1)//2, dtype=np.uint8)
    for p in range(3, n+1, 2):
        if omega[p//2]:
            continue
        power = p
        while power <= n:
            for j in range(power//2, len(omega), power):
                omega[j] += 1
            power *= p
    freq = np.zeros(24, dtype=np.int64)
    # For x = 2**a * m with m odd, Omega(x) = a + Omega(m).
    a, limit = 0, n
    while limit:
        for i in range(1 if a == 0 else 0, (limit+1)//2):
            freq[a+omega[i]] += 1
        a += 1
        limit //= 2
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
