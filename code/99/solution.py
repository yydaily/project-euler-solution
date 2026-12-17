from math import log
from pathlib import Path


def score(row):
    base, exponent = map(int, row.replace(",", " ").split())
    return exponent * log(base)


with Path(__file__).with_name("in").open() as data:
    line, _ = max(enumerate(data, 1), key=lambda item: score(item[1]))
    print(line)
