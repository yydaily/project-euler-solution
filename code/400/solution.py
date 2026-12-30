MOD = 10**18


def winning(n):
    if n <= 1:
        return 0
    grundy = [0, 1]
    for _ in range(2, n + 1):
        grundy.append(1 + (grundy[-1] ^ grundy[-2]))

    # The lowest bit on which target and Grundy value differ never changes.
    if grundy[n] == 1:
        return 0
    diff = grundy[n] ^ 1
    bit = diff & -diff
    stride = 2 * bit
    size = (1 << max(grundy).bit_length()) // stride
    current, below = [0] * size, [0] * size
    current[0] = 1
    total = 0
    for k in range(n, 1, -1):
        # All targets at this level have the same remainder modulo stride.
        skip = int(grundy[k] % stride == bit)
        if skip:
            total += current[0]
        left, right = grundy[k - 1] // stride, grundy[k - 2] // stride
        following = [0] * size
        for i in range(skip, size):
            count = current[i]
            if count:
                a = (i - skip) ^ right
                b = (i - skip) ^ left
                below[a] = (below[a] + count) % MOD
                following[b] = count
        current, below = below, following
    if grundy[1] % stride == bit:
        total += current[0]
    return total % MOD


if __name__ == "__main__":
    print(winning(10_000))
