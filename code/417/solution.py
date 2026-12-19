"""Odd-only sieve and vectorized multiplicative orders. Requires NumPy."""
from math import isqrt

import numpy as np


def is_period(exponents, primes):
    result = np.ones_like(primes)
    for bit in range(int(exponents.max()).bit_length() - 1, -1, -1):
        result = result * result % primes
        # Multiplying the squared residue by 10 is safe at this limit.
        result = np.where((exponents >> bit) & 1, result * 10 % primes, result)
    return result == 1


def prime_orders(primes, factor):
    order = primes - 1
    remaining = order.copy()
    active = np.arange(len(primes))
    while active.size:
        m = remaining[active]
        q = np.where(m % 2 == 0, 2, factor[m // 2])
        q = np.where(q == 0, m, q)
        remaining[active] //= q
        trial = order[active] // q
        ok = is_period(trial, primes[active])
        order[active[ok]] = trial[ok]
        active = active[remaining[active] > 1]
    return order


def solve(limit):
    size = (limit + 1) // 2
    factor = np.zeros(size, dtype=np.uint16)
    for p in range(3, isqrt(limit) + 1, 2):
        if not factor[p // 2]:
            factor[p*p//2::p] = p
    orders = np.zeros(size, dtype=np.int32)
    orders[0] = 1
    for start in range(1, size, 500_000):
        indices = start + np.flatnonzero(factor[start:start+500_000] == 0)
        indices = indices[indices != 2]  # Omit 5.
        orders[indices] = prime_orders(2*indices + 1, factor)

    for p in range(isqrt(limit) | 1, 2, -2):
        if p == 5 or factor[p // 2]:
            continue
        period = int(orders[p // 2])
        power = p
        while power <= limit:
            if power > p and pow(10, period, power) != 1:
                period *= p
            target = orders[power//2::power]
            target[:] = np.lcm(orders[:len(target)], period)
            power *= p

    # Restore all powers of 2 and 5 with prefix sums over odd cores.
    orders[0] = 0
    total = 0
    a = limit
    while a:
        b = a
        while b:
            total += int(orders[:(b+1)//2].sum(dtype=np.int64))
            b //= 5
        a //= 2
    return total


if __name__ == "__main__":
    print(solve(10**8))
