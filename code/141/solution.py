from math import gcd, isqrt


def progressive_squares(limit):
    squares = set()
    a = 2
    while a**3 + 1 < limit:
        cube = a**3
        for b in range(1, a):
            if cube * b + b * b >= limit:
                break
            if gcd(a, b) != 1:
                continue
            # The progression is c*b^2, c*a*b, c*a^2.
            c = 1
            while True:
                n = c * (cube * b * c + b * b)
                if n >= limit:
                    break
                if isqrt(n)**2 == n:
                    squares.add(n)
                c += 1
        a += 1
    return squares


print(sum(progressive_squares(10**12)))
