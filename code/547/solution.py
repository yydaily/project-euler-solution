from math import asinh, hypot, fsum


def integral(a, b):
    # Integral over two points in the same rectangle, without normalization.
    x, y = a*a, b*b
    r = hypot(a, b)
    v = a**5 + b**5 + r*(3*x*y-x*x-y*y)
    return (v + 2.5*(a*y*y*asinh(a/b)+b*x*x*asinh(b/a)))/15


def solve(n):
    pref = [[0.0]*(n+1) for _ in range(n+1)]
    for i in range(1, n+1):
        for j in range(1, n+1):
            pref[i][j] = (integral(i, j) + pref[i-1][j] + pref[i][j-1]
                          - pref[i-1][j-1])

    def rect(a, b, w, h):
        return pref[a+w][b+h]-pref[a+w][b]-pref[a][b+h]+pref[a][b]

    terms = []
    full = integral(n, n)
    for x in range(1, n-1):
        for y in range(1, n-1):
            w, h = n-x-1, n-y-1
            cross = (rect(x, y, w, h)-rect(x, 0, w, h)
                     - rect(0, y, w, h)+rect(0, 0, w, h))
            terms.append((w*h*(full+integral(x, y))-2*cross)/(n*n-x*y)**2)
    return fsum(terms)


if __name__ == "__main__":
    print(f"{solve(40):.4f}")
