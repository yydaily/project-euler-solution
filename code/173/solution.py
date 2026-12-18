from math import isqrt


def count(limit):
    # For thickness a and hole side h, the tile count is 4*a*(a+h).
    bound = limit // 4
    return sum(bound // a - a for a in range(1, isqrt(bound) + 1))


if __name__ == "__main__":
    print(count(1_000_000))
