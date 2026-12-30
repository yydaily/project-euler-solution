MOD = 10**9


def parity_product(f, g, bit):
    # Extract powers of the requested parity from f(x)*g(-x).
    out = [0]*len(f)
    for i, a in enumerate(f):
        for j in range(bit ^ (i & 1), len(g), 2):
            out[(i+j)//2] += a * (-g[j] if j & 1 else g[j])
    return [x % MOD for x in out]


def solve(n):
    # Generating function for the states reachable from (1, 0, 0, 0).
    p = [1, 0, -2, -2, -1, 3, 0, 2]
    q = [1, -2, -2, 1, 3, 5, -4, 2, -4]
    n -= 1
    while n > 0:
        p = parity_product(p, q, n & 1)
        q = parity_product(q, q, 0)
        n //= 2
    return p[0]


if __name__ == "__main__":
    print(f"{solve(100000):09d}")
