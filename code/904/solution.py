from math import asin, atan, pi, tan


def perimeter(degrees, limit):
    angle = degrees * pi / 180
    root = tan(asin(4 * tan(angle) / 3) / 4)
    best = (1.0, 0, 0)
    for target in (root, (1-root)/(1+root)):
        a, b, c, d = 0, 1, 1, 1
        while True:
            p, q = a+c, b+d
            if p*p + q*q > limit:
                break
            if p < target*q:
                a, b = p, q
            else:
                c, d = p, q
        for p, q in ((a, b), (c, d)):
            if p == 0 or p == q:
                continue
            u, v, w = q*q-p*p, 2*p*q, p*p+q*q
            if w % 2 == 0:
                u, v, w = u//2, v//2, w//2
            scale = limit // w
            error = abs(atan(3*u*v / (2*w*w)) - angle)
            best = min(best, (error, -u*v*scale*scale, (u+v+w)*scale))
    return best[2]


def solve():
    return sum(perimeter(i**(1/3), 10**10) for i in range(1, 45001))


if __name__ == "__main__":
    print(solve())
