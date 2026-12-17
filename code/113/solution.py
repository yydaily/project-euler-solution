from math import comb


def non_bouncy(digits):
    increasing = comb(digits + 9, 9) - 1
    decreasing = comb(digits + 10, 10) - 1 - digits
    # Nine constant-digit numbers of each length belong to both groups.
    return increasing + decreasing - 9 * digits


if __name__ == "__main__":
    print(non_bouncy(100))
