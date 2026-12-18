from math import factorial

FACT = [factorial(i) for i in range(10)]


def next_sum(y):
    # Move one unit left, then pack the remaining suffix with nines.
    place, suffix = 1, 0
    while True:
        y, digit = divmod(y, 10)
        place *= 10
        suffix += digit
        if suffix and y % 10 < 9:
            nines, lead = divmod(suffix - 1, 9)
            return (y + 1) * place + (lead + 1) * 10**nines - 1


def sg(i):
    nines, lead = divmod(i, 9)
    y = (lead + 1) * 10**nines - 1
    length = y // FACT[9] + 36  # At most d copies of d for d < 9.
    best = None
    while y <= length * FACT[9]:
        remainder = y
        counts = []
        for d in range(9, 0, -1):
            copies, remainder = divmod(remainder, FACT[d])
            counts.append(copies)
        # At equal length, prefer more copies of the first differing small digit.
        key = (sum(counts), [-c for c in reversed(counts)])
        if best is None or key < best:
            best = key
            length = key[0]
        y = next_sum(y)
    return sum(-(j + 1) * c for j, c in enumerate(best[1]))


if __name__ == "__main__":
    print(sum(sg(i) for i in range(1, 151)))
