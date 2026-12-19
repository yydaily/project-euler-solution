from math import comb


def pairs(length, d):
    # Ordered pairs in range(length) that agree modulo d.
    k = (length-1)//d
    return length + k*(2*length - (k+1)*d)


def solve(m, n):
    x, y = m+1, n+1
    v = x*y
    limit = max(m, n)
    phi = list(range(limit+1))
    jordan = [i*i for i in range(limit+1)]
    for p in range(2, limit+1):
        if phi[p] == p:
            for j in range(p, limit+1, p):
                phi[j] -= phi[j]//p
                jordan[j] -= jordan[j]//(p*p)

    g1 = g2 = 0
    for d in range(1, limit+1):
        count = (pairs(x, d)*pairs(y, d)-v)//2
        g1 += phi[d]*count
        g2 += jordan[d]*count
    lines3 = g1 - comb(v, 2)
    lines4 = (g2 - 3*g1 + 2*comb(v, 2))//2
    general = comb(v, 4) - (v-3)*lines3 + 3*lines4

    # Sum of doubled triangle areas, excluding the vertical contribution to g2.
    widths = x*x*(x*x-1)//12
    vertical = x*y*y*(y*y-1)//12
    area = (y*y*((y*y-1)*(11*widths + comb(x, 2)) + 6*widths)
            - 6*(g2-vertical))//36
    boundary = (v-2)*g1 - 2*(g2-g1)
    return general + area - boundary + 2*(comb(v, 3)-lines3)


if __name__ == "__main__":
    print(solve(12345, 6789) % 135707531)
