SIZE = 250
MOD = 10**16


def combine(a, b):
    result = [0] * SIZE
    for i, x in enumerate(a):
        for j, y in enumerate(b):
            result[(i + j) % SIZE] += x * y
    return [value % MOD for value in result]


def solve():
    # i^i mod 250 repeats every 500 terms. Keep the first 250 for the tail.
    block = [1] + [0] * (SIZE - 1)
    for i in range(1, 501):
        shift = pow(i, i, SIZE)
        block = [(block[j] + block[j - shift]) % MOD for j in range(SIZE)]
        if i == 250:
            result = block

    repeats = 500
    while repeats:
        if repeats & 1:
            result = combine(result, block)
        repeats >>= 1
        if repeats:
            block = combine(block, block)
    return (result[0] - 1) % MOD


if __name__ == "__main__":
    print(f"{solve():016d}")
