from math import isqrt


def denominator(n, limit):
    root = isqrt(n)
    # The current continued fraction tail is (sqrt(n) + m) / d.
    m, d, a = 0, 1, root
    previous, q = 1, 0
    while a * q + previous <= limit:
        previous, q = q, a * q + previous
        m = d * a - m
        d = (n - m * m) // d
        a = (root + m) // d

    # Compare the convergent with the last admissible intermediate fraction.
    t = (limit - previous) // q
    # The tail is strictly between a and a + 1, and previous / q <= 1.
    if 2 * t < a:
        return q
    if 2 * t > a:
        return t * q + previous
    bound = (2 * t * d - m) * q + d * previous
    if bound > 0 and bound * bound > n * q * q:
        return t * q + previous
    return q


if __name__ == "__main__":
    print(sum(denominator(n, 10**12) for n in range(2, 100001) if isqrt(n)**2 != n))
