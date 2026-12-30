from math import isqrt
from bisect import bisect_right

# Bounds for the target and the two examples, from the exponent profiles.
LIMIT = 4_000_000
BASE_LIMIT = 100_000


def primes_up_to(n, *, stream=False):
    # Odd integer 2*i+1 occupies slot i.
    sieve = bytearray([1]) * ((n+1)//2)
    for p in range(3, isqrt(n)+1, 2):
        if sieve[p//2]:
            sieve[p*p//2::p] = bytes((n-p*p)//(2*p)+1)
    def primes():
        if n >= 2:
            yield 2
        for p in range(3, n+1, 2):
            if sieve[p//2]:
                yield p

    return primes() if stream else list(primes())


def solve(n, r):
    split = []
    allowed = [True] * (isqrt(BASE_LIMIT)+1)
    for p in primes_up_to(LIMIT, stream=True):
        if p % 5 in (1, 4):
            split.append(p)
        if p < len(allowed) and p % 5 not in (2, 3):
            for j in range(p, len(allowed), p):
                allowed[j] = False

    # Minimum sum of exponents whose incremented product is t.
    cost = list(range(2*r+2))
    cost[1] = 0
    for t in range(2, len(cost)):
        cost[t] = min(d-1 + cost[t//d] for d in range(2, t+1) if t % d == 0)

    def search(x, i, t):
        if t == 2:
            return max(0, bisect_right(split, x)-i)
        total = 0
        while i < len(split):
            p = split[i]
            if p**cost[t] > x:
                break
            rest, d = x//p, 2
            while rest and d <= t:
                if t % d == 0:
                    if d == t:
                        total += 1
                    elif p**cost[t//d] <= rest:
                        total += search(rest, i+1, t//d)
                d += 1
                rest //= p
            i += 1
        return total

    total = 0
    for q in range(1, len(allowed)):
        if allowed[q]:
            base = q*q
            while base <= BASE_LIMIT:
                total += search(n//base, 0, 2*r) + search(n//base, 0, 2*r+1)
                base *= 5
    return total


if __name__ == "__main__":
    print(solve(10**15, 40))
