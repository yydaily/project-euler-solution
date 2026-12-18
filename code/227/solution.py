from math import sqrt


def expectation(players):
    half = players // 2
    # The bounded root of r^2 + 10r + 1 = 0 gives the boundary correction.
    power = (-1 / (5 + sqrt(24))) ** half
    correction = 3 * players / sqrt(96) * (1 - power) / (1 + power)
    return 1.5 * half * half + correction


if __name__ == "__main__":
    print(f"{expectation(100):.6f}")
