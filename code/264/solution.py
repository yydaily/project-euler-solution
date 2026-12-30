from math import fsum, gcd, hypot, isqrt


def perimeters(limit):
    # B+C = g*(p,q), B-C = t*(-q,p). A is the lowest vertex.
    bound = limit // 5 + 10
    for g in range(1, bound + 1):
        # q >= 1 implies 2*abs(p) <= p*p + q*q. Parity forces t == g mod 2.
        first = isqrt(max(0, 3 * g * g - 20 * g - 1)) + 1
        first += (first + g) % 2
        last = isqrt(3 * g * g + 20 * g + 100)
        for t in range(first, last + 1, 2):
            d = 3 * g * g - t * t
            radius = min(bound // g, (40 * g + 100) // abs(d))
            # The sign of d is the sign of 2*g*p - 5.
            low, high = (2 // g + 1, radius) if d > 0 else (-radius, min(radius, 2 // g))
            for p in range(low, high + 1):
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
