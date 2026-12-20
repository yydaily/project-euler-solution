MOD = 1_000_000_007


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


def solve(digits):
    matrix = [[0]*27 for _ in range(27)]
    for state, row in enumerate(matrix):
        a, b, c = state//9, state//3 % 3, state % 3
        row[9*((a+1) % 3)+3*b+c] += 4
        row[9*((c+1) % 3)+3*a+b] += 3
        row[9*((b+1) % 3)+3*c+a] += 3
    paths = power(matrix, digits-1)
    total = 0
    for state in range(27):
        counts = (state//9, state//3 % 3, state % 3)
        if counts.count(2) % 3 == 0:
            # First digit has three choices in each residue class.
            total += 3*sum(paths[start][state] for start in (18, 12, 10))
    return total % MOD


if __name__ == "__main__":
    print(solve(100000))
