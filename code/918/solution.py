def solve(n):
    a, b = 1, 2
    m = (n + 1) // 2
    for i in range(m.bit_length() - 2, -1, -1):
        if (m >> i) & 1:
            a, b = a - 3 * b, 2 * b
        else:
            a, b = 2 * a, a - 3 * b
    return 4 - (3 if n % 2 else 1) * a


if __name__ == "__main__":
    print(solve(1000000000000))
