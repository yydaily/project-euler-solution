from fractions import Fraction
from math import factorial


def solve(n):
    counts = [1] + [0]*(2*n-1)
    for m in range(1, 2*n):
        for k in range(m-1, -1, -1):
            counts[k] *= k+1
            if k:
                counts[k] += (m-k)*counts[k-1]
    return Fraction(counts[n-1], factorial(2*n-1))


if __name__ == "__main__":
    print(f"{float(solve(80)):.10f}")
