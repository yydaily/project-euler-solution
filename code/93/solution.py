from fractions import Fraction
from functools import cache
from itertools import combinations


@cache
def results(mask):
    if mask & (mask - 1) == 0:
        return {Fraction(mask.bit_length() - 1)}

    values = set()
    left = (mask - 1) & mask
    while left:
        right = mask ^ left
        # Split at the last operation, including the two-pair grouping.
        if left < right:
            for a in results(left):
                for b in results(right):
                    values.update((a + b, a * b, a - b, b - a))
                    if b:
                        values.add(a / b)
                    if a:
                        values.add(b / a)
        left = (left - 1) & mask
    return values


def run_length(digits):
    values = results(sum(1 << d for d in digits))
    n = 0
    while n + 1 in values:
        n += 1
    return n


if __name__ == "__main__":
    best = max(combinations(range(10), 4), key=run_length)
    print("".join(map(str, best)))
