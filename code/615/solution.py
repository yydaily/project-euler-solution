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
    bound = 1
    while True:
        limit = bound << shift
        values = []

        def visit(x, start):
            values.append(x)
            if x & 1 or x//2*3 > limit:
                return
            half = x//2
            for j in range(start, len(primes)):
                child = half * primes[j]
                if child > limit:
                    break
                visit(child, j)

        x = 1 << shift
        while x <= limit:
            visit(x, 0)
            x *= 2
        if len(values) >= rank:
            values.sort()
            return values[rank-1] * pow(2, factors-shift, MOD) % MOD
        bound = min(2*bound, rank)


if __name__ == "__main__":
    print(solve(10**6, 10**6))
