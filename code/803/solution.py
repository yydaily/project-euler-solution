from string import ascii_letters

from numba import njit

A, MASK = 25214903917, (1 << 48)-1


@njit
def matches(x, digits, radix):
    for i in range(1, len(digits)):
        x = (A*x+11) & MASK
        if (x >> 16) % radix != digits[i] % radix:
            return False
    return True


@njit
def locate(digits):
    result = found = 0
    for low in range(65536):
        first = (digits[0] << 16)+low
        if not matches(first, digits, 4):
            continue
        for s in range(first, MASK+1, 52*65536):
            if matches(s, digits, 52):
                result = s
                found += 1
    if found != 1:
        raise ValueError("Expected one match")
    return result


def state(word):
    return locate(tuple(map(ascii_letters.index, word)))


def solve():
    x, target = state("PuzzleOne"), state("LuckyText")
    steps, a, b = 0, A, 11
    for i in range(48):
        if (x ^ target) & (1 << i):
            x = (a*x+b) & MASK
            steps += 1 << i
        b = (a+1)*b & MASK
        a = a*a & MASK
    return steps


if __name__ == "__main__":
    print(solve())
