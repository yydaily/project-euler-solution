MOD = 900497239


def solve(n):
    if n < 2:
        return 0
    older, last = 0, 2
    total = power = 2
    for _ in range(3, n + 1):
        block = (8*older + power*(2*power + 4)) % MOD
        total = (total + block) % MOD
        older, last = last, block
        power = 2*power % MOD
    return total


if __name__ == "__main__":
    print(solve(10000))
