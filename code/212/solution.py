def cuboids(count):
    s = [0] * (6 * count + 1)
    for k in range(1, len(s)):
        if k <= 55:
            s[k] = (100003 - 200003 * k + 300007 * k**3) % 1_000_000
        else:
            s[k] = (s[k - 24] + s[k - 55]) % 1_000_000
    for i in range(1, len(s), 6):
        x, y, z = (v % 10000 for v in s[i:i + 3])
        dx, dy, dz = (1 + v % 399 for v in s[i + 3:i + 6])
        yield x, y, z, x + dx, y + dy, z + dz


def volume(boxes):
    total = 0
    for i, (x, y, z, X, Y, Z) in enumerate(boxes):
        # Count only the part not covered by any later box.
        overlaps = []
        for j in range(i + 1, len(boxes)):
            a, b, c, A, B, C = boxes[j]
            if a >= X:
                break
            if b >= Y or B <= y or c >= Z or C <= z:
                continue
            # a >= x, so the intersections remain sorted by their left edge.
            overlaps.append((a, max(b, y), max(c, z), min(A, X), min(B, Y), min(C, Z)))
        total += (X - x) * (Y - y) * (Z - z) - volume(overlaps)
    return total


if __name__ == "__main__":
    print(volume(sorted(cuboids(50_000))))
