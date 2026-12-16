def next_common_number():
    # H(h) = T(2h - 1). For P(p) = H(h), x = 6p - 1 and y = 4h - 1
    # satisfy x^2 - 3y^2 = -2. Start at the given match, 40755.
    x, y = 6 * 165 - 1, 4 * 143 - 1
    while True:
        # Multiplication by 2 + sqrt(3) generates consecutive solutions.
        x, y = 2 * x + 3 * y, x + 2 * y
        if x % 6 == 5 and y % 4 == 3:
            h = (y + 1) // 4
            return h * (2 * h - 1)


print(next_common_number())
