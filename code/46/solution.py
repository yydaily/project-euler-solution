from itertools import count
from math import isqrt


# Only odd numbers >= 3 are queried. Index i represents 2*i + 1.
composite = bytearray()


def is_odd_prime(n):
    global composite
    if n // 2 >= len(composite):
        composite = bytearray(n)  # Sieve odd numbers below 2*n.
        for p in range(3, isqrt(2 * n - 1) + 1, 2):
            if not composite[p // 2]:
                start = p * p // 2
                composite[start::p] = b"\x01" * ((n - 1 - start) // p + 1)
    return not composite[n // 2]


def is_counterexample(n):
    # k = 0 rules out primes. All remainders are odd and at least 3.
    for k in range(isqrt((n - 3) // 2) + 1):
        if is_odd_prime(n - 2 * k * k):
            return False
    return True


for n in count(9, 2):
    if is_counterexample(n):
        print(n)
        break
