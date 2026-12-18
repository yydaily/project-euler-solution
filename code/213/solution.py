def solve(size, steps):
    neighbors = []
    for r in range(size):
        for c in range(size):
            neighbors.append([x * size + y for x, y in
                              ((r - 1, c), (r + 1, c), (r, c - 1), (r, c + 1))
                              if 0 <= x < size and 0 <= y < size])

    expected = 0.0
    # For an even board, reflect into one quadrant, then across its diagonal.
    for r in range(size // 2):
        for c in range(r + 1):
            # prob[i] is the chance to reach this target starting from i.
            prob = [0.0] * (size * size)
            prob[r * size + c] = 1.0
            for _ in range(steps):
                prob = [sum(prob[j] for j in adj) / len(adj) for adj in neighbors]
            empty = 1.0
            for p in prob:
                empty *= 1 - p
            expected += (4 if r == c else 8) * empty
    return expected


if __name__ == "__main__":
    print(f"{solve(30, 50):.6f}")
