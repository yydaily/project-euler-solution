def count_entries(rows):
    place = 1
    while place <= rows // 7:
        place *= 7

    # total covers smaller prefixes, weight tracks the equal prefix.
    total, weight = 0, 1
    while place:
        digit = rows // place % 7
        total = total * 28 + weight * digit * (digit + 1) // 2
        weight *= digit + 1
        place //= 7
    return total


print(count_entries(10**9))
