def prime_factors(n):
    p = 2
    while p * p <= n:
        if n % p == 0:
            yield p
            while n % p == 0:
                n //= p
        p += 1
    if n > 1:
        yield n


def repunit_length(n):
    # The order of 10 modulo 9n divides phi(9n).
    modulus = 9 * n
    order = modulus
    for p in prime_factors(modulus):
        order -= order // p
    for p in prime_factors(order):
        while order % p == 0 and pow(10, order // p, modulus) == 1:
            order //= p
    return order


threshold = 1_000_000
n = threshold + 1
while n % 5 == 0 or repunit_length(n) <= threshold:
    n += 2
print(n)
