def max_digit_sum():
    best = 0
    threshold = 1
    for a in range(99, 0, -1):
        power = a**99
        if power < threshold:
            break  # Smaller bases cannot produce enough digits either.
        if a % 10 == 0:
            continue  # (10k)^b only appends zeros to k^b.

        for b in range(99, 0, -1):
            if power < threshold:
                break
            digits = str(power).encode("ascii")
            digit_sum = sum(digits) - 48 * len(digits)
            if digit_sum > best:
                best = digit_sum
                # At most best // 9 digits cannot beat the current record.
                threshold = 10 ** (best // 9)
            power //= a
    return best


if __name__ == "__main__":
    print(max_digit_sum())
