from math import gcd


def singular_perimeters(limit):
    count = bytearray(limit + 1)
    m = 2
    while 2 * m * (m + 1) <= limit:
        # Opposite parity and coprimality generate each primitive triple once.
        for n in range(1 + m % 2, m, 2):
            perimeter = 2 * m * (m + n)
            if perimeter > limit:
                break
            if gcd(m, n) != 1:
                continue
            for length in range(perimeter, limit + 1, perimeter):
                if count[length] < 2:
                    count[length] += 1
        m += 1
    return count.count(1)


if __name__ == "__main__":
    print(singular_perimeters(1_500_000))
