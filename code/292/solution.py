from collections import defaultdict
from math import gcd, isqrt


def polygons(limit):
    half = limit // 2
    directions = [(1, 0, 1), (0, 1, 1)]
    for x in range(1, half):
        for y in range(1, half):
            length = isqrt(x * x + y * y)
            if length <= half and length * length == x * x + y * y and gcd(x, y) == 1:
                directions.extend([(x, y, length), (-x, y, length)])

    # Each direction contributes either nothing or one positive multiple.
    dp = {(0, 0, 0): 1}
    degenerate = 1  # The empty polygon.
    for dx, dy, cost in sorted(directions, key=lambda v: -v[2]):
        degenerate += half // cost
        nxt = dp.copy()
        for (x, y, length), ways in dp.items():
            while True:
                x += dx
                y += dy
                length += cost
                if length > limit or x * x + y * y > (limit - length) ** 2:
                    break
                key = x, y, length
                nxt[key] = nxt.get(key, 0) + ways
        dp = nxt

    # Negate the lower half. Its displacement must now equal the upper one.
    groups = defaultdict(list)
    for (x, y, length), ways in dp.items():
        groups[x, y].append((length, ways))
    total = -degenerate
    for group in groups.values():
        group.sort()
        remaining = sum(w for length, w in group)
        j = len(group) - 1
        for length, ways in group:
            while j >= 0 and group[j][0] + length > limit:
                remaining -= group[j][1]
                j -= 1
            total += remaining * ways
    return total


if __name__ == "__main__":
    print(polygons(120))
