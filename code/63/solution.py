from math import floor, log10

# base**n >= 10**(n-1) iff n * (1 - log10(base)) <= 1.
print(sum(floor(1 / (1 - log10(base))) for base in range(1, 10)))
