def solve():
    # Bit s records whether sum s occurs at least once or at least twice.
    seen = [0] * 51
    repeated = [0] * 51
    seen[0] = 1
    total = 0
    for i in range(1, 101):
        square = i * i
        total += square
        for k in range(min(i, 50), max(1, i - 50) - 1, -1):
            added = seen[k - 1] << square
            repeated[k] |= (repeated[k - 1] << square) | (seen[k] & added)
            seen[k] |= added

    # Complementary 50-element subsets pair unique sums to total.
    unique = seen[50] ^ repeated[50]
    return bin(unique).count("1") * total // 2


if __name__ == "__main__":
    print(solve())
