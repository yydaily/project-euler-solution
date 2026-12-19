from fractions import Fraction


def expected(n):
    return sum(Fraction((1 << (i-1))-1, i) for i in range(2, n+1))


if __name__ == "__main__":
    print(f"{float(expected(30)):.2f}")
