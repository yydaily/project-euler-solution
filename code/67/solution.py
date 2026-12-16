from pathlib import Path


def max_path(data):
    rows = int(next(data))
    best = [0] * rows
    for row in range(rows):
        values = list(map(int, next(data).split()))
        if len(values) != row + 1:
            raise ValueError("Invalid triangle row")
        # Moving right to left keeps both parents in the previous row.
        for col in range(row, 0, -1):
            parent = best[col - 1] if col == row else max(best[col - 1], best[col])
            best[col] = parent + values[col]
        best[0] += values[0]
    return max(best)


if __name__ == "__main__":
    with Path(__file__).with_name("in").open() as data:
        print(max_path(data))
