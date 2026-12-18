def quotient(n):
    # Append digits in numeric order. Each remainder needs just its first prefix.
    seen = bytearray(n)
    queue = [(0, 0)]
    for remainder, value in queue:
        for digit in range(1 if not value and not remainder else 0, 3):
            q, r = divmod(10 * remainder + digit, n)
            if r == 0:
                return 10 * value + q
            if not seen[r]:
                seen[r] = 1
                queue.append((r, 10 * value + q))


if __name__ == "__main__":
    print(sum(quotient(n) for n in range(1, 10001)))
