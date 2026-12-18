from collections import defaultdict


def compatible_pairs(width):
    pairs = []

    # Extend only the shorter row. Only the other endpoint can cause a new crack.
    def extend(x, y, a, b):
        if x == y:
            if x == width:
                pairs.append((a, b))
            return
        for length in (2, 3):
            end = min(x, y) + length
            if end > width:
                continue
            seam = 0 if end == width else 1 << end
            if x < y:
                extend(end, y, a | seam, b)
            else:
                extend(x, end, a, b | seam)

    # The first bricks must differ. Generate each unordered pair once.
    extend(2, 3, 1 << 2, 1 << 3)
    return pairs


def solve():
    pairs = compatible_pairs(32)
    ways = {row: 1 for pair in pairs for row in pair}
    for _ in range(4):
        new = defaultdict(int)
        for a, b in pairs:
            new[a] += ways[b]
            new[b] += ways[a]
        ways = new

    # Join two five-row walls across their middle seam in either order.
    return 2 * sum(ways[a] * ways[b] for a, b in pairs)


if __name__ == "__main__":
    print(solve())
