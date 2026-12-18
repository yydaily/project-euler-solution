from math import gcd, isqrt


def primes_up_to(bound):
    sieve = bytearray([1]) * (bound + 1)
    for p in range(2, isqrt(bound) + 1):
        if sieve[p]:
            sieve[p * p::p] = bytes((bound - p * p) // p + 1)
    return [p for p in range(3, bound + 1, 2) if sieve[p]]


def semiprimes(limit, primes, is_prime):
    bound = isqrt(limit)
    # Sieve F(i) = i^2 - i + 1. Each new factor r has roots i and 1-i.
    rest = [i * i - i + 1 for i in range(bound + 1)]
    factors = {p: [] for p in primes}
    for i in range(2, bound + 1):
        r = rest[i]
        if r == 1:
            continue
        for start in (i, r + 1 - i):
            for j in range(start, bound + 1, r):
                while rest[j] % r == 0:
                    rest[j] //= r
                    if j in factors:
                        factors[j].append(r)

    total = 0
    for p in primes:
        divisors = [1]
        for r in set(factors[p]):
            base = divisors[:]
            for _ in range(factors[p].count(r)):
                base = [d * r for d in base]
                divisors.extend(base)
        value = p * p - p + 1
        for d in divisors:
            q = value // d - p + 1
            if p < q <= limit // p and is_prime(q):
                total += p * q
    return total


def solve(limit):
    primes = primes_up_to(isqrt(limit))

    def is_prime(q):
        for p in primes:
            if p * p > q:
                break
            if q % p == 0:
                return False
        return True  # All candidates are odd and greater than 2.

    def extend(m, phi, start):
        total = 0
        for j in range(start, len(primes)):
            p = primes[j]
            a = m * p
            high = limit // a
            if high <= p:
                break
            if gcd(m, p - 1) != 1:
                continue
            b = phi * (p - 1)
            diff = a - b
            # k = (a*q - 1)/(diff*q + b) increases with the last prime q.
            low_k = (a * p - 1) // (diff * p + b)
            high_k = (a * high - 1) // (diff * high + b)
            for k in range(2 * (low_k // 2 + 1), high_k + 1, 2):
                den = a - k * diff
                num = k * b + 1
                if num % den == 0 and is_prime(num // den):
                    total += a * (num // den)
            if p * p < high:
                total += extend(a, b, j + 1)
        return total

    total = semiprimes(limit, primes, is_prime)
    for i, p in enumerate(primes):
        if p**3 > limit:
            break
        total += extend(p, p - 1, i + 1)
    return total


if __name__ == "__main__":
    print(solve(2 * 10**11))
