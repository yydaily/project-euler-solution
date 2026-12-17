from collections import deque


def fillings(length, minimum=3):
    recent = deque([1] * minimum)
    ways = red = 1
    for n in range(minimum, length + 1):
        ways += red
        # Add endings with a new minimum-length block for the next row.
        red += recent.popleft()
        recent.append(ways)
    return ways


if __name__ == "__main__":
    print(fillings(50))
