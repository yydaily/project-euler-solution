from math import isqrt

PRIMES = [2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47]
# Eppstein's complete census of consecutive 47-smooth numbers.
# https://11011110.github.io/blog/2007/03/23/smooth-pairs.html
BOUND = 1_109_496_723_125


def smooth(n):
    for p in PRIMES:
        while n % p == 0:
            n //= p
    return n == 1


def solve():
    products = [1]
    for p in PRIMES:
        products += [d*p for d in products]
    total = count = 0
    for d in products[1:]:
        root = a = isqrt(d)
        m, den, prev, x = 0, 1, 0, 1
        positive = False
        while a*x + prev <= 2*BOUND + 1:
            prev, x = x, a*x + prev
            m = den*a - m
            den = (d - m*m) // den
            if positive and den == 1 and x % 2:
                n = x // 2
                if smooth(n) and smooth(n+1):
                    total += n
                    count += 1
            positive = not positive
            a = (root + m) // den
    assert count == 1502
    return total


if __name__ == "__main__":
    print(solve())
