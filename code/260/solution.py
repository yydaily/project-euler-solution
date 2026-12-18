def solve(limit):
    pairs = [0] * (limit + 1)
    fixed = [0] * (limit + 1)
    by_gap = [0] * (limit + 1)
    triples = [0] * (limit + 1)
    mask = (1 << (limit + 1)) - 1
    total = 0
    for x in range(limit + 1):
        for y in range(x, limit + 1):
            gap = y - x
            if pairs[x] >> y & 1:
                continue
            # Each set bit rules out one value of z by a legal move.
            blocked = (pairs[x] | pairs[y] | by_gap[gap] |
                       (fixed[x] << y) | (fixed[y] << x) | (triples[gap] << x))
            free = mask & ~blocked & (-1 << y)
            if not free:
                continue
            z = (free & -free).bit_length() - 1
            total += x + y + z
            for a, b, c in ((x, y, z), (x, z, y), (y, z, x)):
                pairs[a] |= 1 << b
                fixed[c] |= 1 << (b - a)
                by_gap[b - a] |= 1 << c
            triples[gap] |= 1 << (z - x)
    return total


if __name__ == "__main__":
    print(solve(1000))
