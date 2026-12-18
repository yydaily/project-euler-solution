from math import isqrt


def length(n):
    radius = 1 << (n - 1)
    square = radius * radius
    splits = 1  # The root contains both colors.
    for level in range(1, n):
        side = 1 << level
        blocks = radius // side
        for start in range(0, radius, side):
            for x in (start, start + 1):
                near = isqrt(square - x * x)
                far = isqrt(square - (x + side - 1) ** 2)
                # Count rows with a black pixel, then remove all-black rows.
                splits += min(blocks, near // side + 1) + (near + side - 1) // side
                splits -= far // side + (far + 1) // side
    return 7 * splits + 2


if __name__ == "__main__":
    print(length(24))
