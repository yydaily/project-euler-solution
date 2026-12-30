from collections import Counter
from math import gcd, isqrt


def polygons(limit):
    half = limit // 2
    directions = [(1, 0, 1), (0, 1, 1)]
    for x in range(1, half):
        for y in range(1, half):
            length = isqrt(x * x + y * y)
            if length <= half and length * length == x * x + y * y and gcd(x, y) == 1:
                directions.extend([(x, y, length), (-x, y, length)])

    dp = [Counter() for _ in range(limit + 1)]
    dp[0][0, 0] = 1
    degenerate = 1  # The empty polygon.
    for dx, dy, cost in sorted(directions, key=lambda v: -v[2]):
        degenerate += half // cost
        # Extending in increasing length handles all multiples without copying dp.
        for length in range(cost, limit + 1):
            rest2 = (limit - length) ** 2
            row = dp[length]
            for (x, y), ways in dp[length - cost].items():
                x += dx
                y += dy
                if x * x + y * y <= rest2:
                    row[x, y] += ways

    # For each displacement, maintain all partners of length at most limit - length.
    remaining = Counter()
    for row in dp:
        remaining.update(row)
    total = -degenerate
    for length, row in enumerate(dp):
        total += sum(ways * remaining[point] for point, ways in row.items())
        remaining.subtract(dp[limit - length])
    return total


if __name__ == "__main__":
    print(polygons(120))
