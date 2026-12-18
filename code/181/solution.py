def count(black, white):
    ways = [[0] * (white + 1) for _ in range(black + 1)]
    ways[0][0] = 1
    # Process each nonempty group type once, allowing unlimited copies.
    for i in range(black + 1):
        for j in range(white + 1):
            if i == j == 0:
                continue
            for b in range(i, black + 1):
                row, source = ways[b], ways[b - i]
                for w in range(j, white + 1):
                    row[w] += source[w - j]
    return ways[black][white]


if __name__ == "__main__":
    print(count(60, 40))
