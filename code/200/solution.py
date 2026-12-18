from math import isqrt

LIMIT = 10**12


def sieve(limit):
    prime = bytearray([1]) * (limit + 1)
    for p in range(2, isqrt(limit) + 1):
        if prime[p]:
            prime[p * p::p] = bytes((limit - p * p) // p + 1)
    return [p for p in range(2, limit + 1) if prime[p]]


def is_prime(n, primes):
    for p in primes:
        if p * p > n:
            break
        if n % p == 0:
            return False
    return n > 1


def prime_proof(n, primes):
    place = 1
    while place <= n:
        digit = n // place % 10
        for replacement in range(10):
            if replacement == digit:
                continue
            candidate = n + (replacement - digit) * place
            if is_prime(candidate, primes):
                return False
        # Other positions cannot remove the factor 2 or 5.
        if n % 2 == 0 or n % 5 == 0:
            break
        place *= 10
    return True


def candidates(primes):
    for q in primes:
        cube = q**3
        if 4 * cube >= LIMIT:
            break
        maximum = isqrt((LIMIT - 1) // cube)
        for p in primes:
            if p > maximum:
                break
            if p != q:
                n = p * p * cube
                if "200" in str(n):
                    yield n


if __name__ == "__main__":
    primes = sieve(isqrt(LIMIT))
    count = 0
    for value in sorted(candidates(primes)):
        if prime_proof(value, primes):
            count += 1
            if count == 200:
                print(value)
                break
    else:
        raise ValueError("Search bound too small")
