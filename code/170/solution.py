from itertools import permutations
from math import gcd, isqrt


def extend(mask, value):
    for digit in str(value):
        bit = 1 << int(digit)
        if mask & bit:
            return -1
        mask |= bit
    return mask


def finish(text, factor, mask):
    if not text:
        return mask == 1023
    for end in range(1, len(text) + 1):
        if end > 1 and text[0] == "0":
            break
        quotient, remainder = divmod(int(text[:end]), factor)
        if remainder:
            continue
        updated = extend(mask, quotient)
        if updated >= 0 and finish(text[end:], factor, updated):
            return True
    return False


def valid(text):
    for cut in range(1, len(text)):
        # The first two inputs use at most nine digits and cannot both start with 9.
        if cut == 9 and text[0] == "9":
            break
        first = int(text[:cut])
        if first % 3:
            continue
        common = gcd(first, int(text[cut:]))
        for d in range(1, isqrt(common) + 1):
            if common % d:
                continue
            for factor in (d, common // d):
                if factor % 3:
                    continue
                mask = extend(extend(0, factor), first // factor)
                if mask >= 0 and finish(text[cut:], factor, mask):
                    return True
    return False


if __name__ == "__main__":
    for digits in permutations("9876543210"):
        candidate = "".join(digits)
        if candidate[0] == "0":
            break
        if valid(candidate):
            print(candidate)
            break
