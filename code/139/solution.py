limit = 100_000_000
# Primitive perimeters from (a+b)^2 - 2c^2 = -1.
previous, perimeter = 2, 12
total = 0
while perimeter < limit:
    total += (limit - 1) // perimeter
    previous, perimeter = perimeter, 6 * perimeter - previous
print(total)
