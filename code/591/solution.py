from math import isqrt, sqrt

SCALE = 10**21
PI = 3141592653589793238462


def closest(d, limit):
    root = a = isqrt(d)
    m, den = 0, 1
    p, q, u, v = 1, 0, 0, 1
    while q <= 2*limit:
        u, p = p, a*p+u
        v, q = q, a*q+v
        m = den*a-m
        den = (d-m*m)//den
        a = (root+m)//den

    # p*v - q*u is either +1 or -1.
    inverse = v*(p*v - q*u)
    center, rem = divmod(PI*q, SCALE)
    fraction = rem / SCALE
    delta = (d*q*q-p*p) / (q*sqrt(d)+p)
    best = float("inf")
    radius = 0
    while radius <= best+2:
        for t in (center-radius, center+radius+1):
            b = (t*inverse) % q
            if 2*b > q:
                b -= q
            a = (t-p*b)//q
            if abs(b) <= limit and abs(a) <= limit:
                error = abs(t-center - fraction + b*delta)
                if error < best:
                    best, answer = error, abs(a)
        radius += 1
    return answer


if __name__ == "__main__":
    print(sum(closest(d, 10**13) for d in range(2, 100) if isqrt(d)**2 != d))
