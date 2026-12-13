import csv
from pathlib import Path


def name_value(name):
    return sum(ord(letter) - ord("A") + 1 for letter in name)


if __name__ == "__main__":
    with Path(__file__).with_name("in").open(newline="") as data:
        names = sorted(name for row in csv.reader(data, skipinitialspace=True) for name in row)

    print(sum(position * name_value(name) for position, name in enumerate(names, start=1)))
