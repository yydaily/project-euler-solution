from math import isqrt


def solve():
    # Each non-square in 1..100 has exactly one integer digit.
    scale = 10 ** (2 * 99)
    total = 0
    for n in range(1, 101):
        if isqrt(n) ** 2 == n:
            continue
        digits = isqrt(n * scale)
        total += sum(map(int, str(digits)))
    return total


if __name__ == "__main__":
    print(solve())
