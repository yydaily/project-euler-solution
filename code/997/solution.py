def solve(x, y, z):
    # Each direction may be the one with a fixed opposite-face pair.
    layers = 2**x + 2**y + 2**z
    pairings = 3 * layers - 12
    signs = 2**(x + y + z - 1)
    return pairings * signs


if __name__ == "__main__":
    print(solve(9, 10, 11))
