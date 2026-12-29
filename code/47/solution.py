def first_run(target):
    counts = bytearray(2)
    streak = 0
    while True:
        low = len(counts)
        high = 2 * low
        counts.extend(bytearray(low))
        # Every proper prime divisor in [low, high) is smaller than low.
        for p in range(2, low):
            if counts[p] != 0:
                continue
            first = (low + p - 1) // p * p
            for m in range(first, high, p):
                counts[m] += 1
        for n in range(low, high):
            factors = counts[n] or 1  # Keep primes marked by zero.
            streak = streak + 1 if factors == target else 0
            if streak == target:
                return n - target + 1


if __name__ == "__main__":
    print(first_run(4))
