perimeter = 1000
for a in range(1, (perimeter - 1) // 3 + 1):
    # Substitute c = perimeter - a - b into a^2 + b^2 = c^2 and solve for b.
    numerator = perimeter * (perimeter - 2 * a)
    denominator = 2 * (perimeter - a)
    b, remainder = divmod(numerator, denominator)
    if remainder:
        continue

    c = perimeter - a - b
    if a < b < c:
        print(a * b * c)
        break
