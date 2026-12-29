from itertools import combinations_with_replacement
from math import factorial

digits = "0123456789"
factorials = {digit: factorial(int(digit)) for digit in digits}
total = 0

# 8 * 9! < 10**7, and the smallest number grows tenfold per extra digit.
for length in range(2, 8):
    lower = 10 ** (length - 1)
    upper = 10 * lower
    for group in combinations_with_replacement(digits, length):
        # Every permutation gives the same sum, so only that sum can match.
        candidate = sum(factorials[digit] for digit in group)
        if lower <= candidate < upper and tuple(sorted(str(candidate))) == group:
            total += candidate

print(total)
