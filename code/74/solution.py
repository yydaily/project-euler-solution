from collections import Counter
from math import factorial

FACTORIAL = [factorial(i) for i in range(10)]


def chain_length(value):
    seen = set()
    while value not in seen:
        seen.add(value)
        total = 0
        while value:
            value, digit = divmod(value, 10)
            total += FACTORIAL[digit]
        value = total
    return len(seen)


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
