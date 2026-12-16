from math import isqrt


def period(n):
    root = isqrt(n)
    first_d = n - root * root
    if first_d == 0:
        return 0

    # The first complete quotient after the integer part is (sqrt(n) + root) / first_d.
    m, d = root, first_d
    length = 0
    while True:
        a = (root + m) // d
        m = a * d - m
        d = (n - m * m) // d
        length += 1
        if m == root and d == first_d:
            return length


if __name__ == "__main__":
    print(sum(period(n) % 2 for n in range(2, 10001)))
