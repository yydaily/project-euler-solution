MOD = 10**9


def multiply(a, b):
    columns = list(zip(*b))
    return [[sum(x*y for x, y in zip(row, col)) % MOD for col in columns]
            for row in a]


def transition():
    # Nine counts followed by nine sums, most recent first.
    m = [[0]*18 for _ in range(18)]
    for i in range(9):
        m[0][i] = 1
        m[9][i] = i + 1
        m[9][i+9] = 10
    for i in range(1, 9):
        m[i][i-1] = m[i+9][i+8] = 1
    return m


def solve():
    m = transition()
    total = 0
    for _ in range(17):
        square = multiply(m, m)
        fourth = multiply(square, square)
        eighth = multiply(fourth, fourth)
        m = multiply(multiply(eighth, fourth), m)
        # The initial vector has only one nonzero entry: count(0) = 1.
        total += m[9][0]
    return total % MOD


if __name__ == "__main__":
    print(f"{solve():09d}")
