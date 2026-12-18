from math import isqrt


def root(p):
    # Find r with 2*r*r = 1 (mod p).
    if p % 8 == 7:
        return pow(2, (p - 3) // 4, p)

    # Tonelli-Shanks variant maintaining t = 2*r*r (mod p).
    q = p - 1
    s = 0
    while q % 2 == 0:
        q //= 2
        s += 1
    z = 3
    while pow(z, (p - 1) // 2, p) == 1:
        z += 1
    c = pow(z, q, p)
    r = pow(2, (q - 1) // 2, p)
    t = 2 * r * r % p
    while t != 1:
        i, power = 0, t
        while power != 1:
            power = power * power % p
            i += 1
        b = pow(c, 1 << (s - i - 1), p)
        r = r * b % p
        c = b * b % p
        t = t * c % p
        s = i
    return r


def solve(limit):
    bound = isqrt(2 * limit * limit - 1)
    # Index i represents the odd number 2*i+1.
    prime = bytearray([1]) * ((bound + 1) // 2)
    for p in range(3, isqrt(bound) + 1, 2):
        if prime[p // 2]:
            start = p * p // 2
            prime[start::p] = bytes((len(prime) - 1 - start) // p + 1)

    composite = bytearray(limit + 1)
    for first in (7, 17):  # Only primes congruent to -1 or 1 modulo 8.
        for p in range(first, bound + 1, 8):
            if not prime[p // 2]:
                continue
            r = root(p)
            for start in (r, p - r):
                if 2 * start * start - 1 == p:
                    start += p  # Keep the prime itself.
                if start <= limit:
                    composite[start::p] = bytes([1]) * ((limit - start) // p + 1)
    return limit - 1 - composite.count(1)


if __name__ == "__main__":
    print(solve(50_000_000))
