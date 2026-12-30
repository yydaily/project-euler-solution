def count(length):
    # Each carry stores one packed row. Field 9*i + diff counts i-digit inputs.
    bits = (10**length).bit_length()
    mask = (1 << bits) - 1
    dp = [0] * 137
    dp[0] = 1
    steps = [[] for _ in range(137)]
    for carry in range(137):
        for digit in range(10):
            new, out = divmod(137 * digit + carry, 10)
            steps[carry].append((new, bits * (9 + digit - out)))

    for _ in range(length):
        nxt = [0] * 137
        for carry, row in enumerate(dp):
            for new, shift in steps[carry]:
                nxt[new] += row << shift
        dp = nxt

    total = 0
    for carry, row in enumerate(dp):
        index = 9 * length + sum(map(int, str(carry)))
        total += (row >> (bits * index)) & mask
    return total


if __name__ == "__main__":
    print(count(18))
