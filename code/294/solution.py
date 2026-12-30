MOD = 10**9


def join(left, right, shift):
    # Each coefficient is below 552*MOD**2, so 72 bits prevent carries.
    width = 72
    mask = (1 << width) - 1
    a = [sum(v << (width * (r * shift % 23)) for r, v in enumerate(row))
         for row in left]
    b = [sum(v << (width * r) for r, v in enumerate(row)) for row in right]
    result = []
    for s in range(24):
        packed = sum(a[i] * b[s - i] for i in range(s + 1))
        # Fold degrees 23..44 onto 0..21 to add residues modulo 23.
        packed += packed >> (23 * width)
        result.append([((packed >> (r * width)) & mask) % MOD for r in range(23)])
    return result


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
