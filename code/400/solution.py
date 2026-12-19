MOD = 10**18


def winning(n):
    grundy = [0, 1]
    for _ in range(2, n + 1):
        grundy.append(1 + (grundy[-1] ^ grundy[-2]))

    # A winning move leaves a nonempty tree of value 1.
    current, below = {1: 1}, {}
    total = 0
    for k in range(n, 1, -1):
        total += current.pop(0, 0)
        left, right = grundy[k - 1], grundy[k - 2]
        following = {}
        for target, count in current.items():
            a = (target - 1) ^ right
            b = (target - 1) ^ left
            below[a] = (below.get(a, 0) + count) % MOD
            following[b] = count
        current, below = below, following
    return (total + current.get(0, 0)) % MOD


if __name__ == "__main__":
    print(winning(10_000))
