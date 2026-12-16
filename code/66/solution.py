from math import isqrt


def minimal_x(D):
    root = isqrt(D)
    if root * root == D:
        return 0

    m, d = 0, 1
    previous, current = 0, 1
    k = 0
    while True:
        a = (root + m) // d
        previous, current = current, a * current + previous
        m = a * d - m
        d = (D - m * m) // d
        k += 1
        # After k terms, p_k**2 - D*q_k**2 = (-1)**k * d.
        if k % 2 == 0 and d == 1:
            return current


if __name__ == "__main__":
    print(max(range(2, 1001), key=minimal_x))
