from math import isqrt
from pathlib import Path
import re


def is_triangle(value):
    # If value = n(n+1)/2, then 8*value + 1 = (2n+1)^2.
    square = 8 * value + 1
    return isqrt(square) ** 2 == square


count = 0
with Path(__file__).with_name("in").open() as words:
    for line in words:
        # Accept both the local word list and the original quoted CSV.
        for word in re.findall(r"[A-Z]+", line):
            value = sum(ord(letter) - ord("A") + 1 for letter in word)
            if is_triangle(value):
                count += 1

print(count)
