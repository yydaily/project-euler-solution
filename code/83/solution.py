from heapq import heappop, heappush
from math import inf
from pathlib import Path


def min_path(grid):
    n = len(grid)
    best = [[inf] * n for _ in range(n)]
    best[0][0] = grid[0][0]
    queue = [(best[0][0], 0, 0)]
    while queue:
        cost, r, c = heappop(queue)
        if cost != best[r][c]:
            continue
        if r == c == n - 1:
            return cost
        for x, y in ((r - 1, c), (r + 1, c), (r, c - 1), (r, c + 1)):
            if 0 <= x < n and 0 <= y < n:
                candidate = cost + grid[x][y]
                if candidate < best[x][y]:
                    best[x][y] = candidate
                    heappush(queue, (candidate, x, y))


if __name__ == "__main__":
    with Path(__file__).with_name("in").open() as data:
        n = int(next(data))
        print(min_path([list(map(int, next(data).split())) for _ in range(n)]))
