import numpy as np
from numba import njit

MOD = 1_000_000_087


@njit
def fraction(n):
    root = int(n**0.5)
    factor = np.ones(root+1, np.int32)
    for p in range(2, root+1):
        if factor[p]:
            for j in range(p*p, root+1, p):
                factor[j] = 0

    size = max(8192, root)
    num = np.empty(size, np.int32)
    den = np.empty(size, np.int32)
    rest = np.empty(size, np.int32)
    product = denominator = 1
    total = 0
    for start in range(2, n+1, size):
        length = min(size, n+1-start)
        for k in range(length):
            num[k] = den[k] = 1
            rest[k] = start+k
        for p in range(2, root+1):
            weight = int(factor[p])
            if not weight:
                continue
            for k in range((-start) % p, length, p):
                den[k] = den[k]*weight % MOD
                x = rest[k]//p
                weight += 2
                while x % p == 0:
                    x //= p
                    weight += 2
                rest[k] = x
                num[k] = num[k]*weight % MOD
            factor[p] = weight

        for k in range(length):
            a, b = num[k], den[k]
            if rest[k] > 1:
                # The remaining prime exceeds sqrt(n), so its square never occurs.
                weight = 1 + 2*((start+k)//rest[k])
                a = a*weight % MOD
                b = b*(weight-2) % MOD
            product = product*a % MOD
            denominator = denominator*b % MOD
            total = (total*b+product) % MOD
    return total, denominator


def solve(n):
    total, denominator = fraction(n)
    return total*pow(denominator, -1, MOD) % MOD


if __name__ == "__main__":
    print(solve(10**7))
