MOD = 10**9


def multiply(a, b):
    columns = list(zip(*b))
    return [[sum(x*y for x, y in zip(row, col)) % MOD for col in columns]
            for row in a]


def solve(n):
    if not n:
        return 1
    state = [[7, 0, 0, 0, 0, 0]]
    step = [[0]*6 for _ in range(6)]
    for i in range(6):
        for j in range(i+1):
            step[i][j] = 1
        if i < 5:
            step[i][i+1] = 6-i

    n -= 1
    while n:
        if n & 1:
            state = multiply(state, step)
        step = multiply(step, step)
        n >>= 1
    return sum(state[0]) % MOD


if __name__ == "__main__":
    print(f"{solve(10**12):09d}")
