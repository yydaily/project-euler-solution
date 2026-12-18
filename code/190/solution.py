def solve():
    numerator = 1
    total = 0
    for m in range(1, 16):
        # At the maximum x_i = 2*i/(m+1). Reuse the numerator for the next m.
        numerator *= (2 * m)**m
        if m >= 2:
            total += numerator // (m + 1)**(m * (m + 1) // 2)
    return total


if __name__ == "__main__":
    print(solve())
