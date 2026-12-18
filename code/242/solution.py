def prefix(size):
    # Sum 2^popcount(i) for 0 <= i < size.
    if size == 0:
        return 0
    half = size // 2
    total = 3 * prefix(half)
    if size % 2:
        total += 1 << bin(half).count("1")
    return total


if __name__ == "__main__":
    print(prefix((10**12 + 3) // 4))
