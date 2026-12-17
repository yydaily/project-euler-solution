from math import isqrt

limit = 100_000
composite = bytearray(limit)
for p in range(2, isqrt(limit - 1) + 1):
    if not composite[p]:
        composite[p * p::p] = b'\x01' * ((limit - 1 - p * p) // p + 1)

total = 2 + 3 + 5  # These primes never divide R(10^n).
for p in range(7, limit):
    if composite[p]:
        continue
    # Keep only the powers of 2 and 5 in p - 1.
    rest = p - 1
    for factor in (2, 5):
        while rest % factor == 0:
            rest //= factor
    exponent = (p - 1) // rest
    if pow(10, exponent, p) != 1:
        total += p
print(total)
