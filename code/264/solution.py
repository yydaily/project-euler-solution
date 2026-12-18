from math import fsum, gcd, hypot, isqrt


def perimeters(limit):
    # B+C = g*(p,q), B-C = t*(-q,p). A is the lowest vertex.
    bound = limit // 5 + 10
    for g in range(1, bound + 1):
        mid = isqrt(3 * g * g)
        for t in range(max(1, mid - 24), mid + 26):
            d = 3 * g * g - t * t
            radius = min(bound // g, (40 * g + 100) // abs(d))
            for p in range(-radius, radius + 1):
                num = 40 * g * p - 100
                if num % d:
                    continue
                q2 = num // d - p * p
                if q2 <= 0:
                    continue
                q = isqrt(q2)
                if q * q != q2 or gcd(abs(p), q) != 1:
                    continue
                u, v = g * p, g * q
                if (u - t * q) % 2 or (v + t * p) % 2:
                    continue
                a = (5 - u, -v)
                b = ((u - t * q) // 2, (v + t * p) // 2)
                c = ((u + t * q) // 2, (v - t * p) // 2)
                if a[::-1] >= b[::-1] or a[::-1] >= c[::-1]:
                    continue
                length = sum(hypot(x - i, y - j) for (x, y), (i, j) in ((a, b), (b, c), (c, a)))
                if length <= limit:
                    yield length


if __name__ == "__main__":
    print(f"{fsum(perimeters(100000)):.4f}")
