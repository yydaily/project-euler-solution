MOD = 1_117_117_717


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


def solve(k):
    # Column vector: S(m), m, g(m+1), 1.
    state = [[12], [4], [2], [1]]
    block = power([[0]*4 for _ in range(4)], 0)
    for i, d in enumerate(map(int, '0431162355')):
        step = [[7, 21, d, d*(13-d)//2-6],
                [0, 7, 0, d], [0, 0, 1, 6-d], [0, 0, 0, 1]]
        block = multiply(step, block)
        if i >= 2:
            state = multiply(step, state)
    return multiply(power(block, k//10-1), state)[0][0]


if __name__ == "__main__":
    print(solve(10**9))
