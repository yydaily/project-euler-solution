from math import sqrt


def gap(a, b):
    return sqrt(200 * (a + b - 50))


# The even and odd chains meet at 30 and 31, with 50 and 49 at the ends.
length = 50 + 49 + gap(30, 31)
length += sum(gap(r, r + 2) for r in range(30, 49))
print(round(1000 * length))
