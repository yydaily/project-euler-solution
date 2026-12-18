from math import comb, factorial
from fractions import Fraction


def probability():
    # Choose three fixed primes, then forbid fixed points among the other 22.
    ways = sum((-1)**j * comb(22, j) * factorial(97 - j) for j in range(23))
    return Fraction(comb(25, 3) * ways, factorial(100))


if __name__ == "__main__":
    print(f"{float(probability()):.12f}")
