from math import gcd


def segments(count):
    seed = 290797
    lines = []
    for _ in range(count):
        coords = []
        for _ in range(4):
            seed = seed * seed % 50515093
            coords.append(seed % 500)
        x, y, u, v = coords
        lines.append((x, y, u - x, v - y))
    return lines


def merge_collinear(lines):
    groups = {}
    for x, y, a, b in lines:
        if a == b == 0:
            continue
        lo, hi = (x, y), (x + a, y + b)
        g = gcd(a, b)
        if lo > hi:
            lo, hi = hi, lo
            g = -g
        u, v = a // g, b // g
        groups.setdefault((u, v, u * y - v * x), []).append((lo, hi))

    merged = []
    for intervals in groups.values():
        intervals.sort()
        lo, hi = intervals[0]
        for left, right in intervals[1:]:
            if left < hi:  # A shared endpoint alone must stay excluded.
                hi = max(hi, right)
                continue
            merged.append((*lo, hi[0] - lo[0], hi[1] - lo[1]))
            lo, hi = left, right
        merged.append((*lo, hi[0] - lo[0], hi[1] - lo[1]))
    return merged


def intersections(lines):
    lines = merge_collinear(lines)
    # Unequal parameters differ by at least 1 / max_det**2.
    size = max((max(abs(a), abs(b)) for _, _, a, b in lines), default=0)
    scale = (2 * size * size) ** 2
    total = 0
    for i, (x, y, a, b) in enumerate(lines):
        single = {}
        for u, v, c, d in lines[:i]:
            det = a * d - b * c
            dx, dy = u - x, v - y
            t = dx * d - dy * c
            if not (0 < t < det or det < t < 0):
                continue
            s = dx * b - dy * a
            if not (0 < s < det or det < s < 0):
                continue

            # Only a single earlier crossing creates a new intersection.
            key = (t * scale) // det
            single[key] = key not in single
        total += sum(single.values())
    return total


if __name__ == "__main__":
    print(intersections(segments(5000)))
