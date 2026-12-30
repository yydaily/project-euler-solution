def count(n):
    if n % 2:
        return 0
    # Low trit = left edge. The others are vertical edges.
    dp = {0: 1}
    for _ in range(n // 2):
        place = 1
        for col in range(n):
            nxt = {}
            for key, ways in dp.items():
                mask, left = divmod(key, 3)
                top = mask // place % 3
                base = (mask - top * place) * 3
                if left and top:
                    if left != top:
                        nxt[base] = nxt.get(base, 0) + ways
                    continue
                v = left + top
                pairs = ((v, 0), (0, v)) if v else ((1, 2), (2, 1))
                for right, down in pairs:
                    if right and col == n - 1:
                        continue
                    target = base + right + 3 * place * down
                    nxt[target] = nxt.get(target, 0) + ways
            dp = nxt
            place *= 3
    # Reflect the top half and reverse all arrows to match the same boundary.
    return sum(ways * ways for ways in dp.values())


if __name__ == "__main__":
    print(count(10))
