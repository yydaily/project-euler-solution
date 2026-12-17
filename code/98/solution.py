import csv
from collections import defaultdict
from math import isqrt
from pathlib import Path


def positions(source, target):
    return tuple(source.index(ch) for ch in target)


def largest_square(words):
    groups = defaultdict(list)
    orders = defaultdict(list)
    longest = 0
    for word in words:
        group = groups["".join(sorted(word))]
        for first in group:
            if first != word:
                orders[positions(first, first)].append(positions(first, word))
                longest = max(longest, len(word))
        group.append(word)

    best = 0
    for root in range(1, isqrt(10**longest - 1) + 1):
        square = root * root
        digits = str(square)
        for order in orders.get(positions(digits, digits), ()):
            if digits[order[0]] == "0":
                continue
            other = int("".join(digits[i] for i in order))
            if isqrt(other)**2 == other:
                best = max(best, square, other)
    return best


if __name__ == "__main__":
    with Path(__file__).with_name("in").open() as data:
        print(largest_square(next(csv.reader(data))))
