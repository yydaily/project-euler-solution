from math import log


def expected(x):
    return 1 + (2 / 3) * log(x) - (2 / 9) * (1 - x ** -3)


if __name__ == "__main__":
    print(f"{expected(40):.10f}")
