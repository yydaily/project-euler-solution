from itertools import combinations, combinations_with_replacement

REVERSIBLE = (1 << 6) | (1 << 9)
SQUARES = [(1 << (i * i // 10), 1 << (i * i % 10)) for i in range(1, 10)]


def display_mask(digits):
    mask = sum(1 << d for d in digits)
    return mask | REVERSIBLE if mask & REVERSIBLE else mask


def displays_squares(a, b):
    for tens, units in SQUARES:
        if not ((a & tens and b & units) or (b & tens and a & units)):
            return False
    return True


if __name__ == "__main__":
    # Keep one entry per original labeling, even if display masks coincide.
    cubes = [display_mask(digits) for digits in combinations(range(10), 6)]
    print(sum(displays_squares(a, b) for a, b in combinations_with_replacement(cubes, 2)))
