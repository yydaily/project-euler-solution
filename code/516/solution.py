from bisect import bisect_right
from itertools import accumulate
from math import isqrt


def prime(n):
    if n % 2 == 0:
        return False
    return all(n % d for d in range(3, isqrt(n)+1, 2))


def solve(limit):
    smooth = [1]
    for p in (2, 3, 5):
        # Appending during iteration also generates higher powers of p.
        for h in smooth:
            if p*h <= limit:
                smooth.append(p*h)
    smooth.sort()
    prefix = list(accumulate(smooth, initial=0))
    primes = [h+1 for h in smooth if 5 <= h < limit and prime(h+1)]

    def visit(base, start):
        bound = limit // base
        total = base * prefix[bisect_right(smooth, bound)]
        for i in range(start, len(primes)):
            if primes[i] > bound:
                break
            total += visit(base*primes[i], i+1)
        return total

    return visit(1, 0) % (1 << 32)


if __name__ == "__main__":
    print(solve(10**12))
