from math import gcd, isqrt


def triangle(n):
    return n*(n+1)//2


def axes(limit):
    total = 0
    # Group R = q*(2*j+1) by its largest power-of-two divisor q.
    q = 1
    while q <= limit:
        n = (limit//q - 1)//2
        h = (q-1)//2
        linear = triangle(n)
        square = n*(n+1)*(2*n+1)//6
        base = q*(2*square + linear) + h*(2*linear + n+1)
        total += 4*q*base - q*(square + linear)
        if q > 1:
            total -= 2*q*square
        q *= 2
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
