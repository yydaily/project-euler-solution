from bisect import bisect_right
from math import isqrt

MOD = 123454321


def solve(factors, rank):
    sieve = bytearray([1]) * (2*rank+1)
    for p in range(2, isqrt(2*rank)+1):
        if sieve[p]:
            sieve[p*p::p] = bytes((2*rank-p*p)//p + 1)
    primes = [p for p in range(3, 2*rank+1, 2) if sieve[p]]
    # (3/2)^35 > 10^6, so 34 powers of two suffice for scaling.
    shift = min(34, factors)
    unit = 1 << shift

    def count(limit):
        def visit(x, start):
            if x & 1:
                return 0
            half = x//2
            twice = 2*limit//half
            end = bisect_right(primes, twice//2, start)
            total = end-start  # All children, including leaves.
            if half % 2 == 0:
                for j in range(start, end):
                    p = primes[j]
                    if p*p > twice:
                        break
                    total += visit(half*p, j)
            return total

        total = 0
        x = unit
        while x <= limit:
            total += 1+visit(x, 0)
            x *= 2
        return total

    lo, hi = unit-1, unit
    while count(hi) < rank:
        lo, hi = hi, min(2*hi, rank*unit)
    while hi-lo > 1:
        mid = (lo+hi)//2
        if count(mid) >= rank:
            hi = mid
        else:
            lo = mid
    return hi * pow(2, factors-shift, MOD) % MOD


if __name__ == "__main__":
    print(solve(10**6, 10**6))
