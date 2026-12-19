from bisect import bisect_right
from math import prod


def sums(weights, modulus):
    values = [0]
    for w in weights:
        values += [(v+w) % modulus for v in values]
    return values


def verify(p, primes):
    factors = [q for q in primes if q*q < p]
    modulus = prod(factors)
    if modulus <= p*p:
        for a in range((p+1)//2, p+modulus+1):
            if a % p and a * (a-p) % modulus == 0:
                return a

    weights = []
    for q in factors:
        m = modulus // q
        weights.append(m * (p * pow(m, -1, q) % q))
    mid = len(weights)//2
    right = sorted(sums(weights[mid:], modulus))
    best = modulus
    for x in sums(weights[:mid], modulus):
        for offset in (x, x-modulus):
            i = bisect_right(right, p-offset)
            while i < len(right):
                a = offset + right[i]
                if a % p:
                    best = min(best, a)
                    break
                i += 1
    return best


def solve(n):
    primes = []
    total = 0
    for p in range(2, n):
        if all(p % q for q in primes if q*q <= p):
            primes.append(p)
            total += verify(p, primes)
    return total


if __name__ == "__main__":
    print(solve(3800))
