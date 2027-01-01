from math import gcd, isqrt


def solve(n):
    allowed = bytearray(n+1)
    allowed[1] = allowed[2] = 1
    composite = bytearray(n+1)
    for p in range(3, n+1, 2):
        if composite[p]:
            continue
        if p*p <= n:
            composite[p*p::p] = b'\x01' * ((n-p*p)//p+1)
        if p % 4 == 1:
            v = p
            while v <= n:
                allowed[v] = 1
                if 2*v <= n:
                    allowed[2*v] = 1
                v *= p

    triangles = {}
    for u in range(1, isqrt(n)+1):
        for w in range(1, min(u-1, isqrt(n-u*u))+1):
            v = u*u+w*w
            if allowed[v] and gcd(u, w) == 1:
                r = w*pow(u, -1, v) % v
                r = min(r, v-r)
                a, b = (r*r+1)//v, ((v-r)**2+1)//v
                if allowed[a] and allowed[b]:
                    triangles[v] = a, b

    paths = {}
    result = 0
    for v in sorted(triangles, reverse=True):
        a, b = triangles[v]
        x, sx = paths.get((a, v), (1, 0))
        y, sy = paths.get((b, v), (1, 0))
        z, sz = paths.get((a, b), (1, 0))
        count = x*y
        inside = x*sy+y*sx+v*count
        result += z*inside+count*(sz+(a+b)*z)
        paths[a, b] = z+count, sz+inside
    return result


if __name__ == "__main__":
    print(solve(10**6))
