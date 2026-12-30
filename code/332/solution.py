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
            # One point per antipodal pair.
            if z*z == rest and (z > 0 or y > 0 or (y == 0 and x > 0)):
                points.append((x, y, z))

    # An octant gives an upper bound. Compare half-angle tangents exactly.
    top, bottom = r, 1
    for x, y, z in points:
        if not x >= y >= z >= 0:
            continue
        # Choose the first vertex with largest absolute coordinate.
        choices = [p for p in points if max(map(abs, p)) <= x]
        for i, (a, b, c) in enumerate(choices):
            u, v, w = y*c - z*b, z*a - x*c, x*b - y*a
            ab = x*a + y*b + z*c
            for p, q, s in choices[i + 1:]:
                det = abs(u*p + v*q + w*s)
                if not det or det * bottom >= 4 * square * top:
                    continue
                ac = x*p + y*q + z*s
                bc = a*p + b*q + c*s
                # Maximize the denominator over both signs of each other vertex.
                den = square + max(ab + abs(ac + bc), -ab + abs(ac - bc))
                if det * bottom < top * den:
                    top, bottom = det, den
    return 2 * square * atan(top / (r * bottom))


if __name__ == "__main__":
    print(f"{sum(map(smallest, range(1, 51))):.6f}")
