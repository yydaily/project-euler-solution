MOD = 10**9


def join(left, right, shift):
    result = [[0] * 23 for _ in range(24)]
    for a, row in enumerate(left):
        for x, count in enumerate(row):
            if not count:
                continue
            base = x * shift % 23
            for b in range(24 - a):
                dest = result[a + b]
                for y, ways in enumerate(right[b]):
                    dest[(base + y) % 23] += count * ways
    return [[v % MOD for v in row] for row in result]


def solve(length):
    result = [[0] * 23 for _ in range(24)]
    result[0][0] = 1
    block = [[0] * 23 for _ in range(24)]
    for d in range(10):
        block[d][d] = 1
    shift = 10
    while length:
        if length & 1:
            result = join(result, block, shift)
        length >>= 1
        if length:
            block = join(block, block, shift)
            shift = shift * shift % 23
    return result[23][0]


if __name__ == "__main__":
    print(solve(11**12))
