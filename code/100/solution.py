# Multiply (2*total - 1) + (2*blue - 1)*sqrt(2) by 3 + 2*sqrt(2).
blue, total = 3, 4
while total <= 10**12:
    blue, total = 3 * blue + 2 * total - 2, 4 * blue + 3 * total - 3
print(blue)
