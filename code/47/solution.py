def first_run(target):
    limit = 1024
    while True:
        counts = bytearray(limit)
        streak = 0
        for n in range(2, limit):
            # Only primes are still unmarked. Count each prime once per multiple.
            if counts[n] == 0:
                for multiple in range(n, limit, n):
                    counts[multiple] += 1

            streak = streak + 1 if counts[n] == target else 0
            if streak == target:
                return n - target + 1
        limit *= 2


if __name__ == "__main__":
    print(first_run(4))
