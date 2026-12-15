from math import prod


def digit_at(position):
    offset = position - 1
    first = width = 1

    # Each block contains 9 * first integers of the same width.
    while offset >= 9 * first * width:
        offset -= 9 * first * width
        first *= 10
        width += 1

    # The quotient selects the integer, the remainder its digit from the left.
    index, digit = divmod(offset, width)
    number = first + index
    return number // 10 ** (width - 1 - digit) % 10


print(prod(digit_at(10**i) for i in range(7)))
