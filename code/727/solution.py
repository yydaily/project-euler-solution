from math import gcd, sqrt


def distance(a, b, c):
    product = a*b*c
    h = product * (a+b+c)
    u = a*b + b*c + c*a
    radius = product / (u + 2*sqrt(h))
    return radius * sqrt((u*u - 3*h) / h)


def solve(limit):
    total = 0.0
    count = 0
    for a in range(1, limit - 1):
        for b in range(a + 1, limit):
            g = gcd(a, b)
            for c in range(b + 1, limit + 1):
                if gcd(g, c) == 1:
                    total += distance(a, b, c)
                    count += 1
    return total / count


if __name__ == "__main__":
    print(f"{solve(100):.8f}")
