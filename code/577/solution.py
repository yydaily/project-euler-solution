from math import comb


def solve(n):
    m, r = divmod(n, 3)
    row = [comb(3*j + r + 3, 3) for j in range(4)]
    total = 0
    for d in range(4):
        total += row[0] * comb(m + 1, d + 2)
        row = [b - a for a, b in zip(row, row[1:])]
    return total


if __name__ == "__main__":
    print(solve(12345))
