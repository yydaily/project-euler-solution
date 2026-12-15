from itertools import product
from math import isqrt


def is_circular(digits):
    for i in range(len(digits)):
        rotation = int(digits[i:] + digits[:i])
        # All rotations are odd and have at least two digits.
        for d in range(3, isqrt(rotation) + 1, 2):
            if rotation % d == 0:
                return False
    return True


count = 4  # The one-digit primes 2, 3, 5 and 7.
for length in range(2, 7):
    # Every digit eventually becomes the units digit.
    for digits in product("1379", repeat=length):
        if is_circular("".join(digits)):
            count += 1

print(count)
