def solve():
    counts = [[0] * 10 for _ in range(10)]
    for first in range(1, 10):
        counts[0][first] = 1
    for length in range(2, 21):
        following = [[0] * 10 for _ in range(10)]
        for b in range(10):
            prefix = 0
            for a in range(10 - b):
                # All previous digits up to a are valid for c = 9 - b - a.
                prefix += counts[a][b]
                following[b][9 - b - a] = prefix
        counts = following
    return sum(map(sum, counts))


if __name__ == "__main__":
    print(solve())
