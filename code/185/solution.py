from itertools import combinations
from math import comb

CLUES = [
    ("5616185650518293", 2),
    ("3847439647293047", 1),
    ("5855462940810587", 3),
    ("9742855507068353", 3),
    ("4296849643607543", 3),
    ("3174248439465858", 1),
    ("4513559094146117", 2),
    ("7890971548908067", 3),
    ("8157356344118483", 1),
    ("2615250744386899", 2),
    ("8690095851526254", 3),
    ("6375711915077050", 1),
    ("6913859173121360", 1),
    ("6442889055042768", 2),
    ("2321386104303845", 0),
    ("2326509471271448", 2),
    ("5251583379644322", 2),
    ("1748270476758276", 3),
    ("4895722652190306", 1),
    ("3041631117224635", 3),
    ("1841236454324589", 3),
    ("2659862637316867", 2),
]


def search(masks, clues):
    if not clues:
        return "".join(str(mask.bit_length() - 1) for mask in masks)

    # Branch on the clue with the fewest possible sets of matches.
    best = None
    for index, (guess, need) in enumerate(clues):
        possible = []
        for i, bit in enumerate(guess):
            if masks[i] == bit:
                need -= 1
            elif masks[i] & bit:
                possible.append(i)
        if need < 0 or need > len(possible):
            return None
        cost = comb(len(possible), need)
        if best is None or cost < best:
            best = cost
            chosen = index, possible, need
            if cost == 1:
                break

    index, possible, need = chosen
    guess = clues[index][0]
    rest = clues[:index] + clues[index + 1:]
    # First exclude every optional match, then restore just the selected ones.
    excluded = masks.copy()
    for i in possible:
        excluded[i] ^= guess[i]
    for matches in combinations(possible, need):
        child = excluded.copy()
        for i in matches:
            child[i] = guess[i]
        result = search(child, rest)
        if result is not None:
            return result
    return None


def solve(clues):
    encoded = [([1 << int(d) for d in guess], need) for guess, need in clues]
    return search([1023] * len(clues[0][0]), encoded)


if __name__ == "__main__":
    print(solve(CLUES))
