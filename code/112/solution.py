def bouncy_end(n):
    digits = str(n)
    up = down = False
    for i in range(1, len(digits)):
        up |= digits[i] > digits[i - 1]
        down |= digits[i] < digits[i - 1]
        if up and down:
            # Every suffix after this prefix is bouncy.
            place = 10 ** (len(digits) - i - 1)
            return n - n % place + place - 1
    return 0


def first_match(factor):
    n, non_bouncy = 1, 0
    while True:
        end = bouncy_end(n)
        if not end:
            non_bouncy += 1
            n += 1
            continue
        target = factor * non_bouncy
        if n <= target <= end:
            return target
        n = end + 1


if __name__ == "__main__":
    print(first_match(100))
