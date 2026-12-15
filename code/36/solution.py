total = 0
# Up to six digits need at most three digits in the left half.
for prefix in range(1, 1000):
    left = str(prefix)
    # A binary palindrome must be odd, so the first decimal digit must be odd too.
    if left[0] in "2468":
        continue

    # Skip the middle digit for odd lengths, e.g. 58 gives 585 and 5885.
    for suffix in (left[:-1], left):
        n = int(left + suffix[::-1])
        bits = format(n, "b")
        if bits == bits[::-1]:
            total += n

print(total)
