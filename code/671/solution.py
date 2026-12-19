MOD = 1_000_004_321


def multiply(a, b):
    columns = list(zip(*b))
    return [[sum(x*y for x, y in zip(row, col)) % MOD for col in columns]
            for row in a]


def power(a, n):
    d = len(a)
    res = [[int(i == j) for j in range(d)] for i in range(d)]
    while n:
        if n % 2:
            res = multiply(res, a)
        a = multiply(a, a)
        n //= 2
    return res


def block(k, n, mode):
    # Pair functions: constant, two single-colour terms, or zero margins.
    width = 2 if mode == 1 else 1
    v = 9*width
    d = v + int(mode != 2)
    m = [[0]*d for _ in range(d)]
    if mode == 0:
        m[v][v] = k-1
        m[0][v] = k-2
        m[v][:9] = [(k-1)*(k-2)]*9
    elif mode == 1:
        m[v][v] = -1
        m[0][v] = m[1][v] = -1
        m[v][:v] = [2-k]*v

    for i in range(1, 9):
        a, b = divmod(i, 3)
        x = width*i
        if a and b:
            for t in range(width):
                m[x+t][x+t-4*width] = 1
            continue
        for c in range(3):
            y = width*(3*(a-1)+c if a else 3*c+b-1)
            if mode == 1:
                change = int(a > 0)  # index of the replaced colour
                keep = 1-change
                m[x+change][y+change] = -1
                m[x+change][y+keep] = -1
                m[x+keep][y+keep] = k-2
            else:
                m[x][y] = k-2 if mode == 0 else -1
    p = power(m, n)
    return sum(p[i][i] for i in range(d)) % MOD


def solve(k, n):
    return (block(k, n, 0) + (k-1)*block(k, n, 1)
            + (k*k-3*k+1)*block(k, n, 2)) * pow(n, -1, MOD) % MOD


if __name__ == "__main__":
    print(solve(10, 10004003002001))
