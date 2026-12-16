from itertools import count
from math import isqrt


def is_odd_prime(n):
    for d in range(3, isqrt(n) + 1, 2):
        if n % d == 0:
            return False
    return True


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
