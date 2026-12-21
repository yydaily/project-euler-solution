def solve(n):
    # tables[d][s][j]: j unordered branches of total size s, avoiding root degree d.
    tables = [None] + [[[0]*(d+1) for _ in range(n)] for d in range(1, n)]
    for table in tables[1:]:
        table[0][0] = 1
    branch = [[0]*n for _ in range(n+1)]
    count = [0]*(n+1)
    answer = 0
    for size in range(1, n+1):
        rooted = 0
        for d in range(1, n):
            row = tables[d][size-1]
            rooted += row[d]
            branch[size][d] = row[d-1]
        count[size] = sum(branch[size])

        edges = 0
        for a in range(1, size):
            b = size-a
            edges += sum(x*(count[b]-y) for x, y in zip(branch[a], branch[b]))
        if size >= 3:
            answer += rooted - edges//2

        for d in range(1, n):
            types = count[size] - branch[size][d]
            if not types:
                continue
            table = tables[d]
            for s in range(n-size-1, -1, -1):
                for j in range(min(s, d-1)+1):
                    old = table[s][j]
                    if not old:
                        continue
                    ways = 1
                    for k in range(1, min(d-j, (n-1-s)//size)+1):
                        ways = ways * (types+k-1) // k
                        table[s+k*size][j+k] += old*ways
    return answer


if __name__ == "__main__":
    print(solve(50))
