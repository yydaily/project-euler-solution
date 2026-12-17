def reaches_89(value):
    while value not in (1, 89):
        total = 0
        while value:
            value, digit = divmod(value, 10)
            total += digit * digit
        value = total
    return value == 89


def count_chains(digits):
    # Leading zeros contribute nothing, so every start has one representation.
    ways = [1]
    for _ in range(digits):
        following = [0] * (len(ways) + 81)
        for s, count in enumerate(ways):
            for digit in range(10):
                following[s + digit * digit] += count
        ways = following

    # Sum zero corresponds only to the excluded all-zero string.
    return sum(ways[s] for s in range(1, len(ways)) if reaches_89(s))


if __name__ == "__main__":
    print(count_chains(7))
