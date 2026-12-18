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


def intersections(lines):
    points = set()
    for i, (x, y, a, b) in enumerate(lines):
        for u, v, c, d in lines[:i]:
            det = a * d - b * c
            dx, dy = u - x, v - y
            t = dx * d - dy * c
            if not (0 < t < det or det < t < 0):
                continue
            s = dx * b - dy * a
            if not (0 < s < det or det < s < 0):
                continue

            # Normalize homogeneous coordinates, keeping the denominator positive.
            px, py = x * det + a * t, y * det + b * t
            g = gcd(px, py, det)
            if det < 0:
                g = -g
            # Coordinates need at most 28 bits each, the denominator 19.
            points.add(((px // g) << 47) | ((py // g) << 19) | (det // g))
    return len(points)


if __name__ == "__main__":
    print(intersections(segments(5000)))
