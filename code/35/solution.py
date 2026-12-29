from itertools import product
from math import isqrt


def group_size(digits):
    # Only the smallest member counts the distinct rotations in its group.
    for i in range(1, len(digits)):
        rotation = digits[i:] + digits[:i]
        if rotation < digits:
            return 0
        if rotation == digits:
            return i
    return len(digits)


def is_circular(digits):
    for i in range(len(digits)):
        rotated = digits[i:] + digits[:i]
        if i and rotated == digits:
            break
        rotation = int(rotated)
        # All rotations are odd and have at least two digits.
        for d in range(3, isqrt(rotation) + 1, 2):
            if rotation % d == 0:
                return False
    return True


count = 4  # The one-digit primes 2, 3, 5 and 7.
for length in range(2, 7):
    # Every digit eventually becomes the units digit.
    for perm in product("1379", repeat=length):
        digits = "".join(perm)
        size = group_size(digits)
        if size and is_circular(digits):
            count += size

print(count)
