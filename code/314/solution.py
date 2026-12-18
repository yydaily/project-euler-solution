from math import hypot, sqrt


def best_corner(ratio, side):
    # A state stores the gain in area - ratio*perimeter, width, area lost
    # and perimeter saved by a corner chain starting at this height.
    dp = [(0.0, 0, 0.0, 0.0)]
    for y in range(1, min(side, int(2 * ratio)) + 1):
        best = (0.0, 0, 0.0, 0.0)
        for z in range(y):
            dy = y - z
            mean = (y + z) / 2
            slope = ratio - mean
            if slope <= 0:
                break
            x = int(dy * slope / sqrt(mean * (2 * ratio - mean)))
            prev, width, loss, saving = dp[z]
            for dx in (x, x + 1):
                saved = dx + dy - hypot(dx, dy)
                gain = prev + ratio * saved - mean * dx
                if gain > best[0]:
                    best = gain, width + dx, loss + mean * dx, saving + saved
        dp.append(best)
    height = max(range(len(dp)), key=lambda i: dp[i][0])
    _, width, loss, saving = dp[height]
    return width, height, loss, saving


def solve(side):
    ratio = side / 4
    while True:
        width, height, loss, saving = best_corner(ratio, side)
        assert 2 * max(width, height) <= side
        updated = (side * side - 4 * loss) / (4 * (side - saving))
        if abs(updated - ratio) < 1e-12:
            return updated
        ratio = updated


if __name__ == "__main__":
    print(f"{solve(500):.8f}")
