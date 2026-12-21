def solve(rank):
    digits = 18
    limit = 9*digits
    ways = [[0]*(limit+1) for _ in range(digits+1)]
    for s in range(2, limit+1):
        ways[0][s] = int(all(s % d for d in range(2, int(s**0.5)+1)))
    for r in range(1, digits+1):
        for s in range(limit-9*r+1):
            ways[r][s] = sum(ways[r-1][s:s+10])

    if not 1 <= rank <= ways[digits][0]:
        return -1
    value = prefix = 0
    for r in reversed(range(digits)):
        for d in range(10):
            block = ways[r][prefix+d]
            if rank > block:
                rank -= block
            else:
                prefix += d
                value = value*10+d
                break
    return value


if __name__ == "__main__":
    print(solve(10000000000000000))
