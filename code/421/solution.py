from math import gcd, isqrt


def primes(limit):
    if limit < 2:
        return
    yield 2
    # Index i represents the odd number 2*i + 1.
    sieve = bytearray(b'\x01') * ((limit + 1) // 2)
    for p in range(3, isqrt(limit) + 1, 2):
        if sieve[p // 2]:
            start = p * p // 2
            sieve[start::p] = bytes((len(sieve) - 1 - start) // p + 1)
    i = sieve.find(1, 1)
    while i >= 0:
        yield 2*i + 1
        i = sieve.find(1, i + 1)


def contribution(p, n):
    d = gcd(p - 1, 15)
    if d == 1:
        return (n + 1) // p * p
    for a in range(2, p):
        g = pow(a, (p - 1) // d, p)
        if g != 1 and (d != 15 or (pow(g, 3, p) != 1 and pow(g, 5, p) != 1)):
            break
    count, x = 0, 1
    for _ in range(d):
        count += (n + x) // p
        x = x * g % p
    return p * count


if __name__ == "__main__":
    print(sum(contribution(p, 10**11) for p in primes(10**8)))
