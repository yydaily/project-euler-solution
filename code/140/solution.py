# The two sequences alternate, with denominators b^2 - ab - a^2 of 11 and 1.
a, b = 2, 5
c, d = 1, 2
total = 0
for pair in range(15):
    total += a * (b + 3 * a) // 11
    total += c * (d + 3 * c)
    a, b = a + b, a + 2 * b
    c, d = c + d, c + 2 * d
print(total)
