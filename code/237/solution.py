MOD = 10**8


def multiply(a, b):
    columns = list(zip(*b))
    return [[sum(x * y for x, y in zip(row, col)) % MOD for col in columns] for row in a]


def tours(n):
    # Rows are destination states: 14, (12 or 34), 23, 12|34, 14|23.
    step = [
        [0, 1, 1, 1, 0],
        [2, 0, 0, 0, 2],
        [1, 0, 0, 0, 0],
        [0, 1, 0, 1, 0],
        [1, 0, 0, 0, 1],
    ]
    state = [[1], [0], [0], [0], [0]]
    n -= 1
    while n:
        if n & 1:
            state = multiply(step, state)
        step = multiply(step, step)
        n >>= 1
    # Only 14 and 14|23 can close a single cycle in the final column.
    return (state[0][0] + state[4][0]) % MOD


if __name__ == "__main__":
    print(tours(10**12))
