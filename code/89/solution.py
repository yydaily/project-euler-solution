from pathlib import Path

VALUES = dict(zip("IVXLCDM", (1, 5, 10, 50, 100, 500, 1000)))
LENGTHS = (0, 1, 2, 3, 2, 1, 2, 3, 4, 2)


def savings(roman):
    number = right = 0
    for symbol in reversed(roman):
        value = VALUES[symbol]
        number += -value if value < right else value
        right = value

    shortest = number // 1000
    for place in (1, 10, 100):
        shortest += LENGTHS[number // place % 10]
    return len(roman) - shortest


if __name__ == "__main__":
    with Path(__file__).with_name("in").open() as data:
        print(sum(savings(line.strip()) for line in data))
