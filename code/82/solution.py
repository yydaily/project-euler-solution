from pathlib import Path


def min_path(grid):
    best = [row[0] for row in grid]
    for col in range(1, len(grid[0])):
        # Enter from the left or move down, then allow upward paths.
        best[0] += grid[0][col]
        for r in range(1, len(grid)):
            best[r] = grid[r][col] + min(best[r], best[r - 1])
        for r in range(len(grid) - 2, -1, -1):
            best[r] = min(best[r], best[r + 1] + grid[r][col])
    return min(best)


if __name__ == "__main__":
    with Path(__file__).with_name("in").open() as data:
        n = int(next(data))
        print(min_path([list(map(int, next(data).split())) for _ in range(n)]))
