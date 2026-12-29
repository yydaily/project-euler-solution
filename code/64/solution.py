from math import isqrt


def period(n):
    root = isqrt(n)
    m, d = root, n - root * root
    if d <= 1:
        return d  # Perfect square or period one.

    # The first unchanged half-step marks the center of the period.
    length = 2
    while True:
        next_m = (root + m) // d * d - m
        if next_m == m:
            return length
        next_d = (n - next_m * next_m) // d
        if next_d == d:
            return length + 1
        m, d = next_m, next_d
        length += 2


if __name__ == "__main__":
    print(sum(period(n) % 2 for n in range(2, 10001)))
