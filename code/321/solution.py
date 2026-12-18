def solve(pairs):
    # x = n+1. Both increasing Pell orbits have predecessor x=1.
    a, b, prev_a, prev_b = 2, 4, 1, 1
    total = 0
    for _ in range(pairs):
        total += a + b - 2
        prev_a, a = a, 6 * a - prev_a
        prev_b, b = b, 6 * b - prev_b
    return total


if __name__ == "__main__":
    print(solve(20))
