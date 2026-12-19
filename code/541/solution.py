from math import comb


def solve(p, digits=8):
    mod = p**digits
    # First values of the sum over complete blocks, skipping multiples of p.
    values = [0]
    for i in range(digits):
        block = sum(pow(i*p+j, -1, mod) for j in range(1, p))
        values.append((values[-1]+block) % mod)
    delta = []
    while values:
        delta.append(values[0])
        values = [(b-a) % mod for a, b in zip(values, values[1:])]

    nodes = [(0, 0)]
    while mod > 1:
        children = []
        for n, h in nodes:
            s = (h//p + sum(comb(n, i)*c for i, c in enumerate(delta))) % mod
            for j in range(p):
                if j:
                    s = (s+pow(n*p+j, -1, mod)) % mod
                if (n or j) and s % p == 0:
                    children.append((n*p+j, s))
        if not children:
            return nodes[-1][0]*p+p-1
        nodes = children
        mod //= p
    raise ValueError("Increase the number of digits")


if __name__ == "__main__":
    print(solve(137))
