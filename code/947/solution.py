from math import gcd

import numpy as np
from numba import njit

MOD = 999999893


@njit
def fixed(d, q):
    x, y = 0, 1
    bit = 1
    while 2*bit <= d:
        bit *= 2
    while bit:
        a, b = x*(2*y-x) % q, (x*x+y*y) % q
        if d & bit:
            x, y = b, (a+b) % q
        else:
            x, y = a, b
        bit //= 2
    g = gcd(x, y-1)
    if not g:
        return q*q
    det = (y-x-1)*(y-1) - x*x
    return gcd(g, q) * gcd(abs(det)//g, q)


@njit
def append_periods(q, p, events):
    base = 3 if p == 2 else 20 if p == 5 else p-1 if p % 5 in (1, 4) else 2*(p+1)
    bound = base * (q//p)
    divisors = []
    i = 1
    while i*i <= bound:
        if bound % i == 0:
            divisors.append(i)
            if i*i != bound:
                divisors.append(bound//i)
        i += 1
    divisors.sort()

    start = len(events)
    for d in divisors:
        count = fixed(d, q)
        for j in range(start, len(events)):
            period, ways = events[j]
            if d % period == 0:
                count -= ways
        if count:
            events.append((d, count))


@njit
def combine(m, period, power, begin, end, events):
    if m == 1:
        return period*period % MOD
    q = power[m]
    total = 0
    for j in range(begin[q], end[q]):
        d, count = events[j]
        new = period // gcd(period, d) * d
        sub = combine(m//q, new, power, begin, end, events)
        total = (total + (count % MOD)*sub) % MOD
    return total


@njit
def solve(limit):
    power = np.zeros(limit+1, dtype=np.int64)
    begin, end = np.zeros_like(power), np.zeros_like(power)
    events = [(1, 1)]
    for p in range(2, limit+1):
        if power[p]:
            continue
        q = p
        while q <= limit:
            for i in range(q, limit+1, q):
                power[i] = q
            begin[q] = len(events)
            append_periods(q, p, events)
            end[q] = len(events)
            q *= p
    total = 0
    for m in range(1, limit+1):
        total += combine(m, 1, power, begin, end, events)
    return total % MOD


if __name__ == "__main__":
    print(solve(1000000))
