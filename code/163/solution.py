def triangles(n):
    # In lattice coordinates the board is x >= 0, y >= 0, x + y <= n.
    lines = [(a, b, k) for a, b in ((1, 0), (0, 1), (1, 1)) for k in range(n + 1)]
    for k in range(1 - n, n):
        lines.extend(((1, -1, k), (2, 1, n + k), (1, 2, n + k)))

    # Store only intersections with earlier lines. Scale by 6 for exact integers.
    cuts = []
    total = 0
    for i, (a, b, c) in enumerate(lines):
        row = {}
        for j, (u, v, w) in enumerate(lines[:i]):
            det = a * v - b * u
            if not det:
                continue
            x = 6 * (c * v - b * w) // det
            y = 6 * (a * w - c * u) // det
            if x >= 0 and y >= 0 and x + y <= 6 * n:
                row[j] = (x, y)
        for j, point in row.items():
            for k in cuts[j]:
                if k in row and row[k] != point:
                    total += 1
        cuts.append(row)
    return total


if __name__ == "__main__":
    print(triangles(36))
