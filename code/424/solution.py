import re
from itertools import combinations
from pathlib import Path


def patterns(size, kind):
    for digits in combinations(range(1, 10), size):
        a, b = divmod(sum(digits), 10)
        if (0 if not a else 1 if a == b else 2) == kind:
            yield sum(1 << x for x in digits), 1 << a, 1 << b


TABLE = {(s, k): list(patterns(s, k)) for s in range(1, 7) for k in range(3)}
SIZE = [bin(x).count("1") for x in range(1024)]


def parse(line):
    width = int(line[0])
    cells = re.findall(r'\([^)]+\)|[A-Z]', line[2:])
    # Index 10 is the fixed leading zero of one-digit clues.
    masks = [1023] * 10 + [1]
    ids = {}
    for i, cell in enumerate(cells):
        if cell == 'O':
            ids[i] = len(masks)
            masks.append(1022)
        elif 'A' <= cell <= 'J':
            ids[i] = ord(cell) - 65
            masks[ids[i]] &= 1022

    groups = []
    for i, cell in enumerate(cells):
        for direction, clue in re.findall(r'([hv])([A-J]+)', cell):
            step = 1 if direction == 'h' else width
            run = []
            j = i + step
            while j in ids:
                run.append(ids[j])
                j += step
            a = 10 if len(clue) == 1 else ord(clue[0]) - 65
            b = ord(clue[-1]) - 65
            kind = 0 if a == 10 else 1 if a == b else 2
            groups.append((run, a, b, TABLE[len(run), kind]))
    return masks, groups


def unique(masks, run):
    used = 0
    for i in run:
        m = masks[i]
        if not m or (SIZE[m] == 1 and used & m):
            return False
        if SIZE[m] == 1:
            used |= m
    for i in run:
        if SIZE[masks[i]] > 1:
            masks[i] &= ~used
    return True


def search(masks, groups):
    while True:
        before = masks.copy()
        if not unique(masks, range(10)):
            return None
        for run, a, b, options in groups:
            if not unique(masks, run):
                return None
            high = low = allowed = 0
            domains = [masks[i] for i in run]
            for digits, h, l in options:
                if masks[a] & h and masks[b] & l and all(m & digits for m in domains):
                    high |= h
                    low |= l
                    allowed |= digits
            if not allowed:
                return None
            masks[a] &= high
            masks[b] &= low
            for i in run:
                masks[i] &= allowed
        if masks == before:
            break

    i = min((i for i, m in enumerate(masks) if SIZE[m] != 1),
            key=lambda i: SIZE[masks[i]], default=None)
    if i is None:
        return int(''.join(str(m.bit_length() - 1) for m in masks[:10]))
    choices = masks[i]
    while choices:
        child = masks.copy()
        child[i] = choices & -choices
        choices -= child[i]
        answer = search(child, groups)
        if answer is not None:
            return answer
    return None


if __name__ == "__main__":
    lines = Path(__file__).with_name("0424_kakuro200.txt").read_text().splitlines()
    print(sum(search(*parse(line)) for line in lines))
