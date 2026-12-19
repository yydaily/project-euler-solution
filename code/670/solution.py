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


def solve(n):
    m = [[0]*10 for _ in range(10)]
    m[9] = [6]*9+[3]  # vertical domino
    m[0][9] = 2
    for i in range(1, 9):
        a, b = divmod(i, 3)
        if a and b:
            m[i][i-4] = 1
        else:
            for c in range(3):
                m[i][3*(a-1)+c if a else 3*c+b-1] = 2
    p = power(m, n-1)
    return sum((4 if i == 9 else 12)*(row[0]+row[9])
               for i, row in enumerate(p)) % MOD


if __name__ == "__main__":
    print(solve(10**16))
