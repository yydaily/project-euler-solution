def triangle(t):
    return (t+1)*(t+2)//2 if t >= 0 else 0


def ways(t, a, b, c):
    return (triangle(t)
            - triangle(t-a-1) - triangle(t-b-1) - triangle(t-c-1)
            + triangle(t-a-b-2) + triangle(t-b-c-2) + triangle(t-c-a-2)
            - triangle(t-a-b-c-3))


def solve(days):
    a, b = 1, 0
    for _ in range(days-1):
        a, b = 2*b, a+b
    lines = (a+1)*(b+1)**2 - a*b*b
    triples = 0
    for mask in range(8):
        x, y, z = mask & 1, (mask >> 1) & 1, mask >> 2
        sign = (-1)**(x+y+z)
        for t in range(a+2*b-x-y-z+1):
            triples += (sign * ways(t, a-x, b-y, b-z)
                        * ways(t, b-x, a-y, b-z)
                        * ways(t, b-x, b-y, a-z))
    return 3*lines*lines - 2*triples


if __name__ == "__main__":
    print(solve(16))
