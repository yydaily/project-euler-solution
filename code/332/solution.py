from math import atan, isqrt


def smallest(r):
    square = r*r
    points = []
    for x in range(-r, r + 1):
        for y in range(-r, r + 1):
            rest = square - x*x - y*y
            if rest < 0:
                continue
            z = isqrt(rest)
            if z*z == rest:
                points.append((x, y, z))
                if z:
                    points.append((x, y, -z))

    # An octant gives an upper bound. Compare half-angle tangents exactly.
    top, bottom = r, 1
    for x, y, z in points:
        if not x >= y >= z >= 0:
            continue
        for i, (a, b, c) in enumerate(points):
            u, v, w = y*c - z*b, z*a - x*c, x*b - y*a
            constant = square + x*a + y*b + z*c
            for p, q, s in points[i + 1:]:
                det = abs(u*p + v*q + w*s)
                if det:
                    den = constant + (x+a)*p + (y+b)*q + (z+c)*s
                    if det * bottom < top * den:
                        top, bottom = det, den
    return 2 * square * atan(top / (r * bottom))


if __name__ == "__main__":
    print(f"{sum(map(smallest, range(1, 51))):.6f}")
