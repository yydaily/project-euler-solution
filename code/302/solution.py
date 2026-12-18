from bisect import bisect_left
from functools import lru_cache
from math import gcd


def count(limit):
    bound = 10**6  # The largest prime occurs at least three times.
    divisor = [0] * (bound + 1)
    primes = []
    for p in range(2, bound + 1):
        if divisor[p] == 0:
            primes.append(p)
            for multiple in range(p, bound + 1, p):
                divisor[multiple] = p

    @lru_cache(None)
    def factors(n):
        result = {}
        while n > 1:
            p = divisor[n]
            result[p] = result.get(p, 0) + 1
            n //= p
        return tuple(result.items())

    def visit(budget, ceiling, phi, common):
        # A prime still appearing once in phi needs a factor at least as large.
        missing = max((p for p, e in phi.items() if e == 1), default=0)
        if missing >= ceiling or missing * missing > budget:
            return 0
        total = int(not missing and common == 1 and gcd(*phi.values()) == 1)
        if budget < 4:
            return total

        start = end = bisect_left(primes, missing)
        while end < len(primes) and primes[end] < ceiling and primes[end]**3 <= budget:
            end += 1
        choices = primes[start:end]
        # Only primes already in phi can be introduced with exponent two.
        choices.extend(q for q in phi if missing <= q < ceiling and q*q <= budget < q**3)
        for p in choices:
            exponent = 2 if p in phi else 3
            left = budget // p**exponent
            updated = phi.copy()
            for q, value in factors(p - 1):
                updated[q] = updated.get(q, 0) + value
            while left:
                updated[p] = phi.get(p, 0) + exponent - 1
                total += visit(left, p, updated, gcd(common, exponent))
                left //= p
                exponent += 1
        return total

    return visit(limit - 1, bound + 1, {}, 0)


if __name__ == "__main__":
    print(count(10**18))
