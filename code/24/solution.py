from math import factorial

digits = list("0123456789")
offset = 1_000_000 - 1
result = []

# With n digits left, each choice of the next digit starts a block of (n - 1)! permutations.
while digits:
    block_size = factorial(len(digits) - 1)
    index, offset = divmod(offset, block_size)
    result.append(digits.pop(index))

print("".join(result))
