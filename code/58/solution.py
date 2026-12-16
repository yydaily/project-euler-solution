from itertools import count
from math import isqrt


def is_odd_prime(n, primes):
    # All candidates are odd and at least 3.
    limit = isqrt(n)
    for p in primes:
        if p > limit:
            break
        if n % p == 0:
            return False
    return True


def spiral_side():
    primes = []
    prime_count = 0
    for side in count(3, 2):
        # Each non-square corner is below side^2, so earlier odd primes suffice.
        square = side * side
        for k in range(1, 4):
            if is_odd_prime(square - k * (side - 1), primes):
                prime_count += 1
        if 10 * prime_count < 2 * side - 1:
            return side

        # Extend the divisor list for the next layer.
        if is_odd_prime(side, primes):
            primes.append(side)


if __name__ == "__main__":
    print(spiral_side())
