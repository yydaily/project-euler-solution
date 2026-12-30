def solve(size, steps):
    cells = size * size
    groups = [[], []]
    for r in range(size):
        for c in range(size):
            neighbors = [x * size + y for x, y in
                         ((r - 1, c), (r + 1, c), (r, c - 1), (r, c + 1))
                         if 0 <= x < size and 0 <= y < size]
            degree = len(neighbors)
            # Missing neighbors point to the extra zero at prob[cells].
            neighbors.extend([cells] * (4 - degree))
            groups[(r + c) % 2].append((r * size + c, *neighbors, degree))

    expected = 0.0
    # For an even board, reflect into one quadrant, then across its diagonal.
    for r in range(size // 2):
        for c in range(r + 1):
            prob = [0.0] * (cells + 1)
            prob[r * size + c] = 1.0
            color = (r + c) % 2
            for _ in range(steps):
                # Every neighbor has the opposite color, so updates are in-place.
                color ^= 1
                for i, a, b, u, v, degree in groups[color]:
                    prob[i] = (prob[a] + prob[b] + prob[u] + prob[v]) / degree
            empty = 1.0
            for cell in groups[color]:
                empty *= 1 - prob[cell[0]]
            expected += (4 if r == c else 8) * empty
    return expected


if __name__ == "__main__":
    print(f"{solve(30, 50):.6f}")
