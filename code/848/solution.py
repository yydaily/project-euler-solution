from fractions import Fraction


def ceiling(x):
    b = 3
    while b < x:
        b *= 2
    return b


def wins(m, n):
    if m == 1:
        return n
    if n == 1:
        return 1
    if m == 2:
        return 2*n-1
    if n == 2:
        return 3
    b = ceiling(n)
    if m > b:
        return b*n-b*b//3
    a = ceiling(m)
    return m*n-a*(3*m-a)//6


def solve():
    total = sum(Fraction(wins(7**i, 5**j), 7**i * 5**j)
                for i in range(21) for j in range(21))
    return f"{float(total):.8f}"


if __name__ == "__main__":
    print(solve())
