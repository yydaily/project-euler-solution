# L = 1 has zero base, so start the sum at L = 17.
previous, current = 1, 17
total = current
for i in range(2, 13):
    previous, current = current, 18 * current - previous
    total += current
print(total)
