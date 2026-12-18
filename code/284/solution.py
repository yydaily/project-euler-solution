def solve(length):
    # Construct the root that is 0 modulo 7^length and 1 modulo 2^length.
    power = 7**length
    root = power * pow(power, -1, 1 << length)
    total = 1  # The trivial positive root.
    left = right = 0
    for i in range(length):
        root, digit = divmod(root, 14)
        other = 8 if i == 0 else 13 - digit
        left += digit
        right += other
        if digit:
            total += left
        if other:
            total += right
    result = ""
    while total:
        total, digit = divmod(total, 14)
        result = "0123456789abcd"[digit] + result
    return result


if __name__ == "__main__":
    print(solve(10000))
