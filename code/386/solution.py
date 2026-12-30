from functools import lru_cache
from math import isqrt


def prime_counts(n):
    # All later arguments are floor quotients of n.
    root = isqrt(n)
    values = [n//i for i in range(1, n//(root+1) + 1)] + list(range(root, 0, -1))
    pi = {x: x-1 for x in values}
    primes = []
    for p in range(2, root+1):
        if pi[p] == pi[p-1]:
            continue
        primes.append(p)
        for x in values:
            if x < p*p:
                break
            pi[x] -= pi[x//p] - pi[p-1]
    return primes, pi


def solve(n):
    primes, pi = prime_counts(n)

    @lru_cache(None)
    def multiply(poly, e):
        # The new coefficients depend on the exponent, not on the prime.
        # Multiply by 1 + x + ... + x^e with a sliding window.
        new = []
        window = 0
        for j in range(len(poly)+e):
            if j < len(poly):
                window += poly[j]
            if j > e:
                window -= poly[j-e-1]
            new.append(window)
        return tuple(new)

    def visit(bound, first, poly):
        # Count every single remaining prime of exponent one in one step.
        half = len(poly)//2
        width = poly[half] + (poly[half-1] if half else 0)
        total = (pi[bound] - first) * width
        for i in range(first, len(primes)):
            p = primes[i]
            if p*p > bound:
                break
            rest, e = bound//p, 1
            while rest:
                new = multiply(poly, e)
                if e > 1:
                    total += new[len(new)//2]
                if rest > p:
                    total += visit(rest, i+1, new)
                rest //= p
                e += 1
        return total

    return 1 + visit(n, 0, (1,))


if __name__ == "__main__":
    print(solve(10**8))
