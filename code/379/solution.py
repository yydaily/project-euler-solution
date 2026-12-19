from math import isqrt

import numpy as np


def small_counts(limit):
    # Prefix sums of the ordered three-factor divisor function.
    pairs = np.zeros(limit + 1, dtype=np.int64)
    for a in range(1, limit+1):
        pairs[a::a] += 1
    triples = np.zeros_like(pairs)
    for a in range(1, limit+1):
        triples[a::a] += pairs[1:limit//a+1]
    return triples.cumsum()


def ordered_triples(x, divisors):
    total, a = 0, 1
    while a**3 <= x:
        y = x // a
        m = isqrt(y)
        # Sort a <= b <= c. Correct multiplicities for a=b and b=c.
        width = m - a + 1
        count = int((y // divisors[a:m+1]).sum()) - (a+m-2)*width//2
        total += 6*count - 3*(y//a-a+1) - 3*width + 1
        a += 1
    return total


def solve(n):
    root = isqrt(n)
    mu = np.ones(root+1, dtype=np.int8)
    prime = np.ones(root+1, dtype=bool)
    for p in range(2, root+1):
        if prime[p]:
            prime[2*p::p] = False
            mu[p::p] *= -1
            mu[p*p::p*p] = 0

    limit = min(n, 100000)
    small = small_counts(limit)
    divisors = np.arange(root+1)
    cut = isqrt(n // (limit+1))
    d = divisors[cut+1:]
    total = int((mu[cut+1:] * small[n // (d*d)]).sum())
    for d in range(1, cut+1):
        if mu[d]:
            total += int(mu[d]) * ordered_triples(n // (d*d), divisors)
    return (total + n) // 2


if __name__ == "__main__":
    print(solve(10**12))
