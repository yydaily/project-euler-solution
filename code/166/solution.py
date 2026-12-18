from collections import Counter


def grids(s):
    # Three columns suffice. The final two fields are the diagonals.
    outer, inner = [], []
    for a in range(10):
        for b in range(10):
            for c in range(10):
                d = s - a - b - c
                if 0 <= d <= 9:
                    columns = (a << 24) | (b << 18) | (c << 12)
                    outer.append(columns | (a << 6) | d)
                    inner.append(columns | (b << 6) | c)

    counts = Counter(x + y for x in outer for y in inner)
    target = s * sum(1 << shift for shift in range(0, 30, 6))
    total = 0
    for key, ways in counts.items():
        # Reflect the lower half vertically, swapping diagonal contributions.
        flipped = (key & ~4095) | ((key & 63) << 6) | ((key >> 6) & 63)
        total += ways * counts[target - flipped]
    return total


if __name__ == "__main__":
    print(2 * sum(grids(s) for s in range(18)) + grids(18))
