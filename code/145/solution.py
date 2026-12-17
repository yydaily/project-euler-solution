max_digits = 9
total = 0
# Even lengths: 20 outer pairs, then 30 choices per inner pair.
ways = 20
for length in range(2, max_digits + 1, 2):
    total += ways
    ways *= 30

# Lengths 4k+3: 5 center digits and alternating carries.
ways = 20 * 5
for length in range(3, max_digits + 1, 4):
    total += ways
    ways *= 20 * 25

print(total)
