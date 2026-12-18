from collections import defaultdict
from itertools import combinations
from math import prod


def count(roots, length):
    states = {(0,) * len(roots): 1}
    for i in range(length):
        following = defaultdict(int)
        for carries, ways in states.items():
            for digit in range(1 if i == 0 else 0, 10):
                if all((c + digit) % r == 0 for c, r in zip(carries, roots)):
                    key = tuple(-(c + digit) // r for c, r in zip(carries, roots))
                    following[key] += ways
        states = following
    return states.get((0,) * len(roots), 0)


def solve(length):
    total = 10**(length - 1)  # Multiples of ten, including 10**length.
    for k in range(1, 4):
        for roots in combinations(range(1, 10), k):
            if prod(roots) <= 9:
                total += (-1)**(k + 1) * count(roots, length)
    return total


if __name__ == "__main__":
    print(solve(16))
