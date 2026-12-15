# To beat 918273645, x must start with 9. Five digits already make x and 2x too long.
# Two- and three-digit values skip length 9 (8 -> 11 and 7 -> 11).
# For four digits, 2x must start with 18 since 19 repeats 9, so x < 9500.
# 90xx contains zero and 91xx repeats the 1 in 2x.
for x in range(9499, 9199, -1):
    candidate = f"{x}{2 * x}"
    if "".join(sorted(candidate)) == "123456789":
        print(candidate)
        break
