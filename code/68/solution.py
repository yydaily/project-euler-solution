from itertools import permutations


def rings():
    # With minimum outer node 6, every line sums to 14.
    # The larger orientation starts with 6,5,3.
    for tail in permutations((1, 2, 4)):
        inner = (5, 3) + tail
        pairs = list(zip(inner, inner[1:] + inner[:1]))
        outer = [14 - a - b for a, b in pairs]
        if set(outer) == {6, 7, 8, 9, 10}:
            yield "".join(f"{c}{a}{b}" for c, (a, b) in zip(outer, pairs))


if __name__ == "__main__":
    print(max(rings()))
