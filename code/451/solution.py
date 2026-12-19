from math import gcd, isqrt
import numpy as np


def solve(limit):
    best = np.ones(limit+1, dtype=np.int32)
    # The extra pair obtained from +/-1 by shifting by n/2.
    best[8::8] = np.arange(5, limit//2+2, 4, dtype=np.int32)
    for a in range(3, isqrt(limit)+1):
        end = limit//a
        # For x = 1 + b*t, solve b*t = -2 (mod a) once per residue.
        table = np.array([(-2*pow(r, -1, a)) % a if gcd(r, a) == 1 else 0
                          for r in range(min(a, end-a+1))], dtype=np.int32)
        for start in range(a+1, end+1, 250_000):
            b = np.arange(start, min(end+1, start+250_000), dtype=np.int32)
            t = table[b % a]
            valid = t != 0
            b = b[valid]
            n = a*b
            x = b*t[valid] + 1
            high = np.maximum(x, n-x)
            extra = n % 8 == 0
            high[extra] = np.maximum(high[extra], n[extra] + n[extra]//2 - high[extra])
            best[n] = np.maximum(best[n], high)
    return int(best[3:].sum())


if __name__ == "__main__":
    print(solve(20_000_000))
