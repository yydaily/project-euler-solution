from itertools import permutations

digits = "0123456789"
# Start with the last two digits, then check each new triple from right to left.
suffixes = [a + b for a, b in permutations(digits, 2)]
for divisor in (17, 13, 11, 7, 5, 3, 2):
    suffixes = [
        digit + suffix
        for suffix in suffixes
        for digit in digits
        if digit not in suffix and int(digit + suffix[:2]) % divisor == 0
    ]

# Only the leading digit remains, and it cannot be zero.
print(sum(int(digit + suffix) for suffix in suffixes for digit in digits[1:] if digit not in suffix))
