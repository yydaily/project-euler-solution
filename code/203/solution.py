from math import comb


def solve():
    # All prime factors of C(n, k) divide n!, with n <= 50.
    squares = [p * p for p in (2, 3, 5, 7, 11, 13, 17, 19, 23, 29, 31, 37, 41, 43, 47)]
    values = {comb(n, k) for n in range(51) for k in range(n // 2 + 1)}
    return sum(v for v in values if all(v % square for square in squares))


if __name__ == "__main__":
    print(solve())
