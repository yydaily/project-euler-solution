from math import comb


def solve(n):
    types = (n**3 + 2*n)//3
    # Three twist classes survive exactly when no corner is monochromatic.
    return comb(types+7, 8) + 2*comb(types-n+7, 8)


if __name__ == "__main__":
    print(solve(10))
