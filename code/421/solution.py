from math import gcd, isqrt


def primes(limit):
    sieve = bytearray(b'\x01') * (limit + 1)
    for i in range(2, isqrt(limit) + 1):
        if sieve[i]:
            sieve[i*i::i] = bytes((limit - i*i) // i + 1)
    p = sieve.find(1, 2)
    while p >= 0:
        yield p
        p = sieve.find(1, p + 1)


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
