from math import asin, fsum, pi, sqrt


def area(r):
    # Both coordinates are at least 1. All calls have r >= 1.5.
    return r * r * (pi / 4 - asin(1 / r)) - sqrt(r * r - 1) + 1


def expected(n):
    # Collect equal radii before summing to avoid subtracting large areas.
    return area(n + 0.5) / n + fsum(area(k + 0.5) / (k * (k + 1)) for k in range(1, n))


if __name__ == "__main__":
    print(f"{expected(100000):.5f}")
