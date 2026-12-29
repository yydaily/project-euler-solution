from math import gcd


def singular_perimeters(limit):
    # Every perimeter is even, so index by half the perimeter.
    half_limit = limit // 2
    count = bytearray(half_limit + 1)
    # Increment 0 and 1, leaving saturated counts of 2 unchanged.
    increment = bytes.maketrans(b"\x00\x01", b"\x01\x02")
    m = 2
    while m * (m + 1) <= half_limit:
        # Opposite parity and coprimality generate each primitive triple once.
        for n in range(1 + m % 2, m, 2):
            half = m * (m + n)
            if half > half_limit:
                break
            if gcd(m, n) != 1:
                continue
            count[half::half] = count[half::half].translate(increment)
        m += 1
    return count.count(1)


if __name__ == "__main__":
    print(singular_perimeters(1_500_000))
