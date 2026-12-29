from collections import Counter
from math import factorial

FACTORIAL = [factorial(i) for i in range(10)]

# Seed every member of the three nontrivial cycles given in the problem.
lengths = {
    169: 3, 363601: 3, 1454: 3,
    871: 2, 45361: 2, 872: 2, 45362: 2,
}


def chain_length(value):
    if value in lengths:
        return lengths[value]

    n, total = value, 0
    while n:
        n, digit = divmod(n, 10)
        total += FACTORIAL[digit]
    length = 1 if total == value else 1 + chain_length(total)
    lengths[value] = length
    return length


def solve():
    # Group six-digit strings by their first factorial sum. Ignore leading zeros.
    ways = Counter({0: 1})
    for _ in range(6):
        following = Counter()
        for total, count in ways.items():
            for digit, value in enumerate(FACTORIAL):
                added = 0 if total == 0 and digit == 0 else value
                following[total + added] += count
        ways = following

    # The only cycles have length at most 3, so a 60-term chain starts off-cycle.
    return sum(count for total, count in ways.items() if total and chain_length(total) == 59)


if __name__ == "__main__":
    print(solve())
