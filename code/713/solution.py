from math import isqrt


def solve(n):
    total = 0
    for i in range(1, isqrt(n - 1) + 1):
        last = (n - 1) // i
        # The diagonal occurs once. Each off-diagonal pair occurs twice.
        total += n - i * i + (last - i) * (2 * n - i * (i + 1 + last))
    return total


if __name__ == "__main__":
    print(solve(10**7))
