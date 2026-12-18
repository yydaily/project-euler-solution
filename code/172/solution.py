from math import comb


def solve():
    # ways[length] counts strings over the digits processed so far.
    ways = [1] + [0] * 18
    for _ in range(10):
        following = [0] * 19
        for length in range(19):
            for copies in range(min(length, 3) + 1):
                following[length] += comb(length, copies) * ways[length - copies]
        ways = following

    # By symmetry one tenth of the strings start with zero.
    return ways[18] // 10 * 9


if __name__ == "__main__":
    print(solve())
