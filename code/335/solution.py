MOD = 7**9


def geometric(base, count):
    # Accumulate blocks of consecutive powers by binary doubling.
    total, block, factor = 0, 1, base
    while count:
        if count & 1:
            total = (total * factor + block) % MOD
        block = block * (factor + 1) % MOD
        factor = factor * factor % MOD
        count //= 2
    return total


def solve(last):
    count = last + 1
    return (geometric(4, count) - geometric(3, count) + 2*geometric(2, count)) % MOD


if __name__ == "__main__":
    print(solve(10**18))
