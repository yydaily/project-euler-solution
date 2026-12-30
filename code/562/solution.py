from math import gcd, isqrt


def fits(x, y, gap):
    # Twice the midpoint has the same coordinate parities as the chord.
    for a in range(x % 2, isqrt(gap)+1, 2):
        b = a*x//y
        b -= (b-y) % 2
        for t in (b, b+2):
            if a*a+t*t+2*abs(a*x-t*y) <= gap:
                return True
    return False


def candidate_ranges(cap, gap):
    # For a possible doubled midpoint (a,-b), bound t = b*x+a*y first.
    for a in range(isqrt(gap)+1):
        for b in range(isqrt(gap-a*a)+1):
            h = a*a+b*b
            if h == 0:
                continue
            limit = (gap-h)//2
            lower = h*(cap-gap)-limit*limit
            upper = isqrt(h*(cap-h))
            if upper*upper < lower:
                continue
            lo = max(1, (b*isqrt(lower)-a*limit)//h)
            hi = min(isqrt(cap//2), (b*upper+a*limit)//h)
            if lo <= hi:
                yield lo, hi


def triangle(r):
    cap = 4*r*r
    best, projection = cap-min(10000, 4*r-2), cap
    result = None
    for lo, hi in candidate_ranges(cap, cap-best):
        for x in range(lo, hi+1):
            y = isqrt(cap-x*x)
            while y >= x:
                length = x*x+y*y
                if length < best:
                    break
                if gcd(x, y) == 1 and fits(x, y, cap-length):
                    v = pow(x, -1, y)
                    u = (x*v-1)//y
                    dot = x*u+y*v
                    near = min(dot, length-dot)
                    if length > best or near < projection:
                        best, projection = length, near
                        result = length, u*u+v*v, (x-u)**2+(y-v)**2
                y -= 1
    if result is None:
        raise ValueError("widen the search band")
    return result


def solve(r):
    a, b, c = triangle(r)
    return (isqrt(a*b*c)+r)//(2*r)


if __name__ == "__main__":
    print(solve(10**7))
