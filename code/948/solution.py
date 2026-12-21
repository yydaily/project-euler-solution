from math import comb


def solve(n):
    length = n - 2
    paths = comb(length, length // 2)
    balanced = 0 if length % 2 else paths // (length // 2 + 1)
    return (1 << n) - 4*paths + balanced


if __name__ == "__main__":
    print(solve(60))
