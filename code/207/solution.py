def solve():
    perfect = 1
    while True:
        # Exactly p perfect partitions for 2^p - 1 <= count <= 2^(p+1) - 2.
        count = max((1 << perfect) - 1, 12345 * perfect + 1)
        if count <= (1 << (perfect + 1)) - 2:
            return count * (count + 1)
        perfect += 1


if __name__ == "__main__":
    print(solve())
