from numba import njit


@njit
def inversions(step, q, length):
    total = prefix = r = 0
    for j in range(1, length+1):
        r = (r+step) % q
        total += (2*prefix-(j-1)*r)//q
        prefix += r
    return total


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
