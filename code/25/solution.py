from math import ceil, log10, sqrt

digits = 1000
sqrt5 = sqrt(5)
phi = (1 + sqrt5) / 2

# F(n) is the nearest integer to phi^n / sqrt(5). The smallest 1000-digit number is 10^999.
index = (digits - 1 + log10(sqrt5)) / log10(phi)
print(ceil(index))
