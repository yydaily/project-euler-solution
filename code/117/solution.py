def tilings(length):
    # F(-3), F(-2), F(-1), F(0). Only the empty row has one tiling.
    a, b, c, d = 0, 0, 0, 1
    for _ in range(length):
        a, b, c, d = b, c, d, a + b + c + d
    return d


if __name__ == "__main__":
    print(tilings(50))
