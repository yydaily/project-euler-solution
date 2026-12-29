def longest_collatz_start(limit):
    lengths = [0] * limit
    lengths[1] = 1
    best = 1

    for start in range(2, limit):
        if start % 2 == 0:
            lengths[start] = 1 + lengths[start // 2]
        else:
            # For odd n >= start, 3*n+1 is even and still above start.
            n = (3 * start + 1) // 2
            steps = 2
            while n >= start:
                if n % 2:
                    n = 3 * n + 1
                    steps += 1
                n //= 2
                steps += 1
            lengths[start] = steps + lengths[n]
        if lengths[start] > lengths[best]:
            best = start
    return best


if __name__ == "__main__":
    print(longest_collatz_start(1_000_000))
