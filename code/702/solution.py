def floor_sums(a, q, n):
    # For f(j) = floor(a*j/q), return three times the sums of
    # f(j), j*f(j), and f(j)*(f(j)+1)/2 for j = 1..n.
    if n == 0:
        return 0, 0, 0
    t, b = divmod(a, q)
    h = b*n//q
    tri = n*(n+1)//2
    u, v, w = floor_sums(q, b, h)
    x = 3*n*h-u
    y = 3*tri*h-w
    z = 3*n*(h*(h+1)//2)-v
    return (x+3*t*tri, y+t*tri*(2*n+1),
            z+t*y+t*t*tri*(n-1)+3*(t*(t+1)//2)*tri)


def inversions(step, q, length):
    x, y, _ = floor_sums(step, q, length)
    return (3*y-(2*length+1)*x)//3


def solve(n):
    triangles = n*(3*n+1)//2
    total = 0
    q = 1
    while q < n:
        pairs = (q-1)*(q-2)//2
        total += triangles-2*pairs+inversions(n % q, q, q-1)
        q *= 2

    # The only remaining scale with uncovered triangles is n < q < 2n.
    length = 2*n-q+1
    inv = length-1+inversions(pow(n, -1, q), q, length-1)
    return total+2*length+length*(length-1)//2+inv


if __name__ == "__main__":
    print(solve(123456789))
