from fractions import Fraction


def expectation(n, k):
    pairs = k*n*(2*k-1)*(2*k*n+k-3)
    return k*n + Fraction(pairs, 3*(k*n+k-1))


if __name__ == "__main__":
    print(round(expectation(10**6, 10)))
