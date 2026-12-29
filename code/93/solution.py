from fractions import Fraction
from functools import cache
from itertools import combinations


def ratios(mask):
    # Split at the last operation, including the two-pair grouping.
    left = (mask - 1) & mask
    while left:
        right = mask ^ left
        if left < right:
            for x in results(left):
                a, b = x.numerator, x.denominator
                for y in results(right):
                    c, d = y.numerator, y.denominator
                    ad, bc, bd = a * d, b * c, b * d
                    yield ad + bc, bd
                    yield a * c, bd
                    yield ad - bc, bd
                    yield bc - ad, bd
                    if c:
                        yield ad, bc
                    if a:
                        yield bc, ad
        left = (left - 1) & mask


@cache
def results(mask):
    if mask & (mask - 1) == 0:
        return {Fraction(mask.bit_length() - 1)}
    return {Fraction(num, den) for num, den in ratios(mask)}


def run_length(digits):
    mask = sum(1 << d for d in digits)
    if mask & (mask - 1) == 0:
        values = results(mask)
    else:
        # The final operation needs only positive integers.
        values = {num // den for num, den in ratios(mask) if num * den > 0 and num % den == 0}
    n = 0
    while n + 1 in values:
        n += 1
    return n


if __name__ == "__main__":
    best = max(combinations(range(10), 4), key=run_length)
    print("".join(map(str, best)))
