from math import gcd


def solve(size):
    n = size * size
    middle = [[0] * n for _ in range(n)]
    for i in range(n):
        for j in range(n):
            dx = j // size - i // size
            dy = j % size - i % size
            steps = gcd(dx, dy)
            for t in range(1, steps):
                middle[i][j] |= 1 << (i + t * (j - i) // steps)

    dp = [[0] * n for _ in range(1 << n)]
    for i in range(n):
        dp[1 << i][i] = 1
    total = 0
    for mask, row in enumerate(dp):
        for i, ways in enumerate(row):
            if not ways:
                continue
            free = ((1 << n) - 1) ^ mask
            while free:
                bit = free & -free
                free -= bit
                j = bit.bit_length() - 1
                if middle[i][j] & ~mask == 0:
                    dp[mask | bit][j] += ways
                    total += ways
    return total


if __name__ == "__main__":
    print(solve(4))
