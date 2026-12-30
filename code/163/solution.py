def triangles(n):
    # In lattice coordinates the board is x >= 0, y >= 0, x + y <= n.
    lines = [(a, b, k) for a, b in ((1, 0), (0, 1), (1, 1)) for k in range(n + 1)]
    for k in range(1 - n, n):
        lines.extend(((1, -1, k), (2, 1, n + k), (1, 2, n + k)))

    # Bit j records an intersection with earlier line j.
    count_bits = getattr(int, "bit_count", lambda x: bin(x).count("1"))
    cuts = []
    total = 0
    for i, (a, b, c) in enumerate(lines):
        row = 0
        seen = [0] * (6 * n + 1)
        for j, (u, v, w) in enumerate(lines[:i]):
            det = a * v - b * u
            if not det:
                continue
            x = 6 * (c * v - b * w) // det
            y = 6 * (a * w - c * u) // det
            if x >= 0 and y >= 0 and x + y <= 6 * n:
                # On this line x determines y unless the line is vertical.
                t = x if b else y
                total += count_bits(row & cuts[j]) - seen[t]
                seen[t] += 1
                row |= 1 << j
        cuts.append(row)
    return total


if __name__ == "__main__":
    print(triangles(36))
