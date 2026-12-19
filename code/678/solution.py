from math import isqrt
import numpy as np
from numba import njit

FILTER = 7*13*19*31*37


def cubes(t, factors, f):
    # d = a+b divides t and satisfies t < d^3 < 4t.
    def visit(i, d):
        if i == len(factors):
            if d**3 <= t:
                return 0
            delta, rem = divmod(4*(t//d)-d*d, 3)
            r = isqrt(delta)
            return int(not rem and r*r == delta and (d-r) % 2 == 0)
        p, v = factors[i]
        total = 0
        for _ in range(v*f+1):
            if d**3 >= 4*t:
                break
            total += visit(i+1, d)
            d *= p
        return total

    return visit(0, 1)


@njit
def higher(n, targets):
    table = np.zeros(FILTER, np.bool_)
    for t in targets:
        table[t % FILTER] = True
    ans = 0
    for e in range(4, 60):
        powers = [1]
        b = 2
        while True:
            v = 1
            for _ in range(e):
                if v > n//b:
                    v = n+1
                    break
                v *= b
            if v >= n:
                break
            for u in powers:
                t = u+v
                if t > n:
                    break
                if table[t % FILTER]:
                    ans += np.searchsorted(targets, t, 'right') - np.searchsorted(targets, t)
            powers.append(v)
            b += 1
    return ans


def solve(n):
    limit = 1
    while (limit+1)**3 <= n:
        limit += 1
    spf = list(range(limit+1))
    for p in range(2, isqrt(limit)+1):
        if spf[p] == p:
            for j in range(p*p, limit+1, p):
                spf[j] = p
    targets = []
    ans = 0
    for c in range(2, limit+1):
        x = c
        factors = []
        while x > 1:
            p = spf[x]
            v = 0
            while x % p == 0:
                v += 1
                x //= p
            factors.append((p, v))
        t, f = c**3, 3
        while t <= n:
            targets.append(t)
            ways = 1
            for p, v in factors:
                if p % 4 == 3 and v*f % 2:
                    ways = 0
                    break
                if p % 4 == 1:
                    ways *= 1+v*f
            ans += ways//2
            if f % 3:
                ans += cubes(t, factors, f)
            t *= c
            f += 1
    return ans+higher(n, np.sort(np.array(targets, dtype=np.int64)))


if __name__ == "__main__":
    print(solve(10**18))
