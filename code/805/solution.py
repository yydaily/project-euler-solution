from functools import lru_cache
from math import gcd

MOD = 1000000007


def factors(x):
    p = 2
    while p*p <= x:
        if x % p == 0:
            yield p
            while x % p == 0:
                x //= p
        p = 3 if p == 2 else p+2
    if x > 1:
        yield x


@lru_cache(maxsize=16)
def order(m):
    period = m
    for p in factors(m):
        period -= period//p
    for p in factors(period):
        while period % p == 0 and pow(10, period//p, m) == 1:
            period //= p
    return period


def smallest(a, b):
    den = 10*b-a
    if den <= 0:
        return 0
    min_len = 1
    while a*10**(min_len-1) < b:
        min_len += 1
    best, digit = MOD, 0
    for d in range(1, 10):
        if den % d:
            continue
        m = den//d
        if gcd(m, 10) != 1:
            continue
        step = order(m)
        length = (min_len+step-1)//step*step
        if length >= best:
            continue
        scale = 10**min(length-1, 8)
        if ((d+1)*a-10*b)*scale >= d*b:
            continue
        best, digit = length, d
    return digit*b*(pow(10, best, MOD)-1)*pow(den, -1, MOD) % MOD


def solve(limit):
    return sum(smallest(u**3, v**3)
               for u in range(1, limit+1)
               for v in range(1, limit+1) if gcd(u, v) == 1) % MOD


if __name__ == "__main__":
    print(solve(200))
