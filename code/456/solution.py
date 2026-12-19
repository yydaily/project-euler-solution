def solve(n):
    # Normalize each line through the origin to the right half-plane.
    keys = []
    x = y = 1
    positive = 0
    for _ in range(n):
        x = x*1248 % 32323
        y = y*8421 % 30103
        a, b = x-16161, y-15051
        if a == b == 0:
            continue
        sign = int(a > 0 or (a == 0 and b > 0))
        slope = (b << 30)//a if a else 1 << 46
        keys.append(2*slope + sign)
        positive += sign
    keys.sort()

    negative = len(keys) - positive
    left_pos = left_neg = total = i = 0
    while i < len(keys):
        slope = keys[i]//2
        start, pos = i, 0
        while i < len(keys) and keys[i]//2 == slope:
            pos += keys[i] & 1
            i += 1
        neg = i-start-pos
        positive -= pos
        negative -= neg
        # The middle direction must have the opposite sign to both ends.
        total += neg*left_pos*positive + pos*left_neg*negative
        left_pos += pos
        left_neg += neg
    return total


if __name__ == "__main__":
    print(solve(2_000_000))
