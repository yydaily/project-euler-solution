from math import atan, log, pi, sqrt


def chocolate(a, b):
    """Volume of a unit-thick coating for a >= b > 0."""
    if a == b:
        return 4*pi*(a*a + a + 1/3)
    c = sqrt(a*a - b*b)
    area = a*a + a*b*b/c * log((a+c)/b)
    curvature = b + a*a/c * atan(c/b)
    return 2*pi*(area + curvature + 2/3)


if __name__ == "__main__":
    print(f"{chocolate(3, 1):.8f}")
