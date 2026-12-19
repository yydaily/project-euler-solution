from collections import Counter
from pathlib import Path

MOD = 999_999_937


def solve(n, beds, desks):
    edges = [[] for _ in range(n+1)]
    for colour, pairs in enumerate((beds, desks)):
        for x, y in pairs:
            edges[x].append((y, colour))
            edges[y].append((x, colour))

    seen = set()
    copies = Counter()
    ans = 1
    for start in range(1, n+1):
        if start in seen:
            continue
        stack = [start]
        size = 0
        degree = [0, 0]
        while stack:
            x = stack.pop()
            if x in seen:
                continue
            seen.add(x)
            size += 1
            for y, colour in edges[x]:
                degree[colour] += 1
                stack.append(y)
        key = (size, *degree)
        copies[key] += 1
        ways = size if sum(degree) == 2*size else 2-size%2
        ans = ans*copies[key]*ways % MOD
    return ans


def read(name):
    return [tuple(map(int, line.split(',')))
            for line in Path(name).read_text().splitlines()]


if __name__ == "__main__":
    print(solve(500, read('0673_beds.txt'), read('0673_desks.txt')))
