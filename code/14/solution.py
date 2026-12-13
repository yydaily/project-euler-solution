def longest_collatz_start(limit):
    lengths = [0] * limit
    lengths[1] = 1
    best = 1

    for start in range(2, limit):
        n = start
        steps = 0
        # All smaller starting numbers already have a known chain length.
        while n >= start:
            if n % 2 == 0:
                n //= 2
            else:
                n = 3 * n + 1
            steps += 1

        lengths[start] = steps + lengths[n]
        if lengths[start] > lengths[best]:
            best = start
    return best


if __name__ == "__main__":
    print(longest_collatz_start(1_000_000))
