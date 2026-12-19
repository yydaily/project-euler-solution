from collections import Counter
from math import comb

PHRASE = "thereisasyetinsufficientdataforameaningfulanswer"
ALPHABET = sorted(set(PHRASE))
LIMIT = 15


def count(remaining, slots):
    # Include the empty suffix, since the prefix itself comes first.
    ways = [1]+[0]*slots
    for copies in remaining.values():
        for length in range(slots, 0, -1):
            for k in range(1, min(length, copies)+1):
                ways[length] += ways[length-k]*comb(length, k)
    return sum(ways)


def rank(word):
    remaining = Counter(PHRASE)
    pos = 0
    for i, ch in enumerate(word):
        for c in ALPHABET:
            if c >= ch:
                break
            if remaining[c]:
                remaining[c] -= 1
                pos += count(remaining, LIMIT-i-1)
                remaining[c] += 1
        remaining[ch] -= 1
        pos += 1
    return pos


def unrank(pos):
    remaining = Counter(PHRASE)
    word = ""
    for slots in range(LIMIT-1, -1, -1):
        for c in ALPHABET:
            if not remaining[c]:
                continue
            remaining[c] -= 1
            size = count(remaining, slots)
            if pos <= size:
                word += c
                pos -= 1
                if pos == 0:
                    return word
                break
            pos -= size
            remaining[c] += 1
    raise ValueError("position out of range")


if __name__ == "__main__":
    target = (rank("legionary")+rank("calorimeters")-rank("annihilate")
              +rank("orchestrated")-rank("fluttering"))
    print(unrank(target))
