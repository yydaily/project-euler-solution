from math import gcd, isqrt


def triangle(n):
    return n*(n+1)//2


def axes(limit):
    total = 0
    for radius in range(3, limit+1):
        half = (radius-1)//2
        step = radius & -radius
        # Corrections for the two possible low powers of 2 in R/gcd(R,r).
        s = step * triangle(half//step)
        total += 4*radius*half - 2*s
        if step > 1:
            total -= 4*((step//2)*triangle(half//(step//2)) - s)
    return total


def power(x, y, k):
    u, v = 1, 0
    for _ in range(k):
        u, v = u*x-v*y, u*y+v*x
    return u, v


def points(a, b, limit):
    # Normalized coordinates (x/d, y/d) in lowest common denominator d.
    seen = set()
    for u in range(2, isqrt(isqrt(limit//2))+1):
        for v in range(1, u):
            c = u*u+v*v
            if 2*c**a > limit:
                break
            if c % 2 == 0 or gcd(u, v) != 1:
                continue
            x, y = u*u-v*v, 2*u*v
            scale = a*c**(a-b)
            for _ in range(4):
                h, k = power(x, y, b)
                s, t = power(x, -y, a)
                real, imag = scale*h + b*s, scale*k + b*t
                g = gcd(real, imag, c**a)
                d = c**a // g
                if (a+b)*d <= limit:
                    seen.add((real//g, imag//g, d))
                    seen.add((real//g, -imag//g, d))
                x, y = -y, x
    return seen


def solve(limit):
    total = axes(limit)
    a = 2
    while 2*5**a <= limit:
        for b in range(1, a):
            if gcd(a, b) == 1:
                for x, y, d in points(a, b, limit):
                    total += (abs(x)+abs(y))*triangle(limit//((a+b)*d))
        a += 1
    return total


if __name__ == "__main__":
    print(solve(10**6))
