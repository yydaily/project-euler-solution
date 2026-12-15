from math import isqrt


def is_prime(value):
    if value < 2:
        return False
    if value % 2 == 0:
        return value == 2
    for d in range(3, isqrt(value) + 1, 2):
        if value % d == 0:
            return False
    return True


limit = 1000
# The first two values are b and 1 + a + b, both at most 2 * limit.
primes = [value for value in range(2, 2 * limit + 1) if is_prime(value)]

longest, product = 0, 0
for b in primes:
    if b > limit:
        break
    for second in primes:
        a = second - b - 1
        if a >= limit:
            break

        n = 2  # Both f(0) and f(1) are prime.
        while is_prime(n * n + a * n + b):
            n += 1
        if n > longest:
            longest, product = n, a * b

print(product)
