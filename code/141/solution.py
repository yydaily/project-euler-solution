from math import gcd, isqrt


def squarefree_part(n):
    for d in range(2, isqrt(n) + 1):
        while n % (d * d) == 0:
            n //= d * d
    return n


def progressive_squares(limit):
    squares = set()
    b = 1
    while (b + 1)**3 * b + b * b < limit:
        required = squarefree_part(b)
        for s in range(1, b + 1):
            # The squarefree part of c must divide b, and vice versa.
            if b % s or squarefree_part(s) != s:
                continue
            t = 1
            while True:
                c = s * t * t
                leading, offset = b * c * c, b * b * c
                if (b + 1)**3 * leading + offset >= limit:
                    break
                t += 1
                if c % required:
                    continue
                a = b + 1
                while True:
                    n = a * a * a * leading + offset
                    if n >= limit:
                        break
                    if isqrt(n)**2 == n and gcd(a, b) == 1:
                        squares.add(n)
                    a += 1
        b += 1
    return squares


print(sum(progressive_squares(10**12)))
