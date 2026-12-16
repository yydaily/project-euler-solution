from itertools import accumulate
from pathlib import Path


def min_path(rows):
    best = list(accumulate(next(rows)))
    for row in rows:
        best[0] += row[0]
        # best[col] is above us, best[col - 1] is already on this row.
        for col in range(1, len(best)):
            best[col] = row[col] + min(best[col], best[col - 1])
    return best[-1]


if __name__ == "__main__":
    with Path(__file__).with_name("in").open() as data:
        print(min_path(list(map(int, line.split())) for line in data))
