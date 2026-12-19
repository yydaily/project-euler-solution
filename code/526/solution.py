from math import gcd
import numpy as np
from numba import njit


def is_prime(n):
    # Deterministic Miller-Rabin for candidates above the bases and below 2^64.
    d = n - 1
    while d % 2 == 0:
        d //= 2
    for a in (2, 325, 9375, 28178, 450775, 9780504, 1795265022):
        x = pow(a, d, n)
        if x == 1 or x == n-1:
            continue
        e = d
        while e < (n-1)//2:
            x = x*x % n
            if x == n-1:
                break
            e *= 2
        else:
            return False
    return True


@njit
def candidates(start, step, primes, limit):
    # Lift admissible offsets one small prime at a time.
    offsets = [0]
    period = 1
    for p in (2, 3, 5, 7, 11, 13, 17, 19):
        new = []
        for t in range(p):
            for r in offsets:
                j = t*period+r
                x = start-2520*j
                for i in range(9):
                    if ((x+i)//step[i]) % p == 0:
                        break
                else:
                    new.append(j)
        offsets = new
        period *= p

    for block in range(0, limit, period):
        for j in offsets:
            x = start-2520*(block+j)
            for p in primes:
                if (-x) % p <= 8:
                    break
            else:
                yield x


def solve(n):
    primes = np.array([p for p in range(23, 2001)
                       if all(p%d for d in range(2, int(p**0.5)+1))])
    best = 0
    # Only two classes can exceed the bound proved for the other cases.
    for r in (311, 2201):
        step = np.array([gcd(r+i, 2520) for i in range(9)])
        for x in candidates(n-(n-r)%2520, step, primes, n//5040):
            if x <= n//2:
                break
            q = [(x+i)//int(d) for i, d in enumerate(step)]
            if all(is_prime(v) for v in q):
                best = max(best, sum(q))
                break
    assert best*2520 > 12499*(n+8)
    return best


if __name__ == "__main__":
    print(solve(10**16))
