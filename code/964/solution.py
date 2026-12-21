from fractions import Fraction
from math import perm


def solve(k):
    n = k*(k-1)//2 + 1
    probability = Fraction(n**(k-2))
    for i in range(2, k+1):
        probability /= perm(n, i)
    return float(probability)


if __name__ == "__main__":
    print(f"{solve(7):.10e}")
