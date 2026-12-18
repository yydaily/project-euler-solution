MOD = 10**9


def solve():
    # Count 19-digit strings, allowing leading zeros.
    ways = [1]
    for _ in range(19):
        following = [0] * (len(ways) + 81)
        for digit in range(10):
            square = digit * digit
            for s, count in enumerate(ways):
                following[s + square] = (following[s + square] + count) % MOD
        ways = following

    # Every position has the same digit sum as the units position.
    units = 0
    for root in range(1, 41):
        for digit in range(1, 10):
            rest = root * root - digit * digit
            if 0 <= rest < len(ways):
                units += digit * ways[rest]
    return units * 111_111_111 % MOD


if __name__ == "__main__":
    print(f"{solve():09d}")
