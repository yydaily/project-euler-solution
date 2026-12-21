def solve(n):
    value = [0]*(n+1)
    ways = [{0: 1}]+[{} for _ in range(n)]
    for k in range(1, n+1):
        child = 2*value[(k-1)//2]
        value[k] = max(0, child+1) if k % 2 else min(0, child-1)
        for s in range(k, n+1):
            row = ways[s]
            for v, count in ways[s-k].items():
                key = v+value[k]
                row[key] = row.get(key, 0)+count
    return sum(count for v, count in ways[n].items() if v <= 0)


if __name__ == "__main__":
    print(solve(300))
