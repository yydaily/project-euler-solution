import re
from itertools import combinations
from pathlib import Path

MOD = 10**9
nodes = []
ids = {}
parent, linked, values, visited = [], [], [], []
epoch = 0


def intern(key):
    if key not in ids:
        ids[key] = len(nodes)
        nodes.append(key if isinstance(key, tuple) else None)
        parent.append(0)
        linked.append(0)
        values.append(0)
        visited.append(0)
    return ids[key]


def parse(line):
    tokens = iter(re.findall(r'[a-z]+|I', line))

    def term():
        name = next(tokens)
        return intern((term(), term()) if name == 'I' else name)

    return term()


def least(a, b):
    global epoch
    epoch += 1
    stamp = epoch

    def root(x):
        while linked[x] == stamp:
            p = parent[x]
            if linked[p] == stamp:
                p = parent[x] = parent[p]
            x = p
        return x

    pending = [(a, b)]
    while pending:
        u, v = pending.pop()
        u, v = root(u), root(v)
        if u == v:
            continue
        if nodes[u] is None:
            u, v = v, u
        parent[v] = u
        linked[v] = stamp
        if nodes[v] is not None:
            left, right = nodes[u]
            first, second = nodes[v]
            pending.append((left, first))
            pending.append((right, second))

    def evaluate(i):
        i = root(i)
        if nodes[i] is None:
            return 0
        if visited[i] == stamp:
            return values[i]
        visited[i] = stamp
        values[i] = -1  # visiting this class again implies a cycle
        first, second = nodes[i]
        x = evaluate(first)
        if x < 0:
            return -1
        y = evaluate(second)
        if y < 0:
            return -1
        s = 1+x+y
        values[i] = (s*s+y-x) % MOD
        return values[i]

    return max(0, evaluate(a))


if __name__ == "__main__":
    expressions = Path('0674_i_expressions.txt').read_text().splitlines()
    roots = [parse(line) for line in expressions]
    total = sum(least(a, b) for a, b in combinations(roots, 2))
    print(f"{total % MOD:09d}")
