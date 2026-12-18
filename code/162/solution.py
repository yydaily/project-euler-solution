def solve():
    # Index by the number of required symbols still missing after the first digit.
    counts = [0, 0, 2, 13]
    total = 0
    for length in range(2, 17):
        following = [0] * 4
        for m, count in enumerate(counts):
            following[m] += (16 - m) * count
            if m:
                following[m - 1] += m * count
        counts = following
        total += counts[0]
    return total


if __name__ == "__main__":
    print(f"{solve():X}")
