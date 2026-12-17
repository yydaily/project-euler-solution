from collections import deque


def single_color(length, tile):
    recent = deque([1] * tile)
    ways = 1
    for _ in range(tile, length + 1):
        ways += recent.popleft()
        recent.append(ways)
    return ways - 1  # Exclude the all-grey row.


if __name__ == "__main__":
    print(sum(single_color(50, tile) for tile in (2, 3, 4)))
