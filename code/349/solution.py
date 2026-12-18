def solve(steps):
    period = 104
    black = set()
    x = y = direction = skipped = 0
    moves = [(0, 1), (1, 0), (0, -1), (-1, 0)]
    while steps:
        old = black.copy()
        sx, sy, facing = x, y, direction
        path = []
        length = min(steps, period)
        for _ in range(length):
            path.append((x, y))
            if (x, y) in black:
                black.remove((x, y))
                direction = (direction - 1) % 4
            else:
                black.add((x, y))
                direction = (direction + 1) % 4
            dx, dy = moves[direction]
            x += dx
            y += dy
        steps -= length
        dx, dy = x - sx, y - sy
        if steps < period or facing != direction or not (dx or dy):
            continue
        # Compare the entire forward half-plane in the ant's moving frame.
        edge = min(a*dx + b*dy for a, b in path)
        before = {(a, b) for a, b in old if a*dx + b*dy >= edge}
        after = {(a - dx, b - dy) for a, b in black
                 if (a - dx)*dx + (b - dy)*dy >= edge}
        if before == after:
            skipped = steps // period * (len(black) - len(old))
            steps %= period
    return skipped + len(black)


if __name__ == "__main__":
    print(solve(10**18))
