def cycle_length(d):
    # Factors of 2 and 5 only affect the non-repeating prefix.
    while d % 2 == 0:
        d //= 2
    while d % 5 == 0:
        d //= 5
    if d == 1:
        return 0

    remainder, length = 10 % d, 1
    while remainder != 1:
        remainder = remainder * 10 % d
        length += 1
    return length


best_denominator, longest = 2, 0
for d in range(999, 1, -1):
    # There are at most d - 1 nonzero remainders.
    if d <= longest:
        break
    length = cycle_length(d)
    if length >= longest:
        best_denominator, longest = d, length

print(best_denominator)
