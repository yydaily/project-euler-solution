from pathlib import Path

with Path(__file__).with_name("in").open() as data:
    rows = int(data.readline())
    triangle = [list(map(int, data.readline().split())) for _ in range(rows)]

# Each entry becomes the best path sum from that position to the bottom.
for row in range(rows - 2, -1, -1):
    below = triangle[row + 1]
    for col in range(row + 1):
        triangle[row][col] += max(below[col], below[col + 1])

print(triangle[0][0])
