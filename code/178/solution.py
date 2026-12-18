def count(low, high):
    # Count step numbers confined to [low, high], with no leading zero.
    ways = [0] * 10
    for digit in range(max(1, low), high + 1):
        ways[digit] = 1
    total = sum(ways)
    for _ in range(2, 41):
        following = [0] * 10
        for digit in range(low, high):
            following[digit] += ways[digit + 1]
            following[digit + 1] += ways[digit]
        ways = following
        total += sum(ways)
    return total


if __name__ == "__main__":
    # Visiting 0 and 9 forces a visit to every digit in between.
    print(count(0, 9) - count(1, 9) - count(0, 8) + count(1, 8))
