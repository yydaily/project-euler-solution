from functools import lru_cache
from math import isqrt


def solve(n):
    limit = min(n, max(2_000_000, isqrt(n)))
    prefix = [1] * (limit+1)
    prefix[0] = 0
    composite = bytearray(limit+1)
    for p in range(2, limit+1):
        if composite[p]:
            continue
        for i in range(p, limit+1, p):
            prefix[i] = -prefix[i]
            composite[i] = 1
        for i in range(p*p, limit+1, p*p):
            prefix[i] = 0
    for i in range(1, limit+1):
        prefix[i] += prefix[i-1]

    @lru_cache(None)
    def mertens(x):
        # Split d*i <= x at the square root and subtract the overlap.
        r = isqrt(x)
        result = 1 - x + r * prefix[r]
        for i in range(2, r + 1):
            q = x // i
            value = prefix[q] if q <= limit else mertens(q)
            result -= value + q * (prefix[i] - prefix[i - 1])
        return result

    # Sum mu(d) times the number of nonzero points divisible by d.
    total, left, previous = 0, 1, 0
    while left <= n:
        q = n // left
        right = n // q
        current = prefix[right] if right <= limit else mertens(right)
        total += (current-previous) * ((q+1)**3 - 1)
        previous, left = current, right+1
    return total


if __name__ == "__main__":
    digits = str(solve(10**10))
    print(digits[:9] + digits[-9:])
