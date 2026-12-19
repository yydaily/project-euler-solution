def solve(n):
    if n < 4:
        return 0
    hit = [0]*256
    for i, word in enumerate(('FREE', 'FARE', 'AREA', 'REEF')):
        code = 0
        for c in word:
            code = 4*code+'AEFR'.index(c)
        hit[code] = 1 << i

    dp = [[1]+[0]*15 for _ in range(64)]
    for _ in range(3, n):
        new = [[0]*16 for _ in range(64)]
        for code, bit in enumerate(hit):
            row = new[code % 64]
            for mask, count in enumerate(dp[code//4]):
                if not mask & bit:
                    row[mask | bit] += count
        dp = new
    return sum(row[15] for row in dp)


if __name__ == "__main__":
    print(solve(30))
