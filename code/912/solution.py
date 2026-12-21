MOD = 10**9 + 7


def join(a, b):
    x, c, s, q = a
    y, d, t, r = b
    return (x+y, (c+d) % MOD, (s+t+x*d) % MOD, (q+r+2*x*t+x*x*d) % MOD)


def prefix(n):
    remaining = n + 1
    blocks = [(1, 0, 0, 0), (2, 1, 1, 1), (4, 2, 4, 10)]
    while blocks[-1][0] < remaining:
        blocks.append(join(join(blocks[-1], blocks[-2]), blocks[-3]))
    result = (0, 0, 0, 0)
    for block in reversed(blocks):
        if block[0] <= remaining:
            result = join(result, block)
            remaining -= block[0]
    return result[3]


def solve():
    return prefix(10**16)


if __name__ == "__main__":
    print(solve())
