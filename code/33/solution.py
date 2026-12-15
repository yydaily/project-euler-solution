from fractions import Fraction
from itertools import combinations

product = Fraction(1)

# Cancelling c in (10a + c) / (10c + b) leaves a/b, with a < b < c.
for a, b, c in combinations(range(1, 10), 3):
    if (10 * a + c) * b == (10 * c + b) * a:
        product *= Fraction(a, b)

print(product.denominator)
