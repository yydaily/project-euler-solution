import re
from itertools import combinations
from pathlib import Path

MOD = 10**9
nodes = []
ids = {}


def intern(key):
    if key not in ids:
        ids[key] = len(nodes)
        nodes.append(key if isinstance(key, tuple) else None)
    return ids[key]


def parse(line):
    tokens = iter(re.findall(r'[a-z]+|I', line))

    def term():
        name = next(tokens)
        return intern((term(), term()) if name == 'I' else name)

    return term()


def least(a, b):
    parent = {}

    def root(x):
        while x in parent:
            x = parent[x]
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
        if nodes[v] is not None:
            pending.extend(zip(nodes[u], nodes[v]))

    values = {}

    def evaluate(i):
        i = root(i)
        if nodes[i] is None:
            return 0
        if i in values:
            return values[i]
        values[i] = -1  # visiting this class again implies a cycle
        x, y = map(evaluate, nodes[i])
        if x < 0 or y < 0:
            return -1
        values[i] = ((1+x+y)**2+y-x) % MOD
        return values[i]

    return max(0, evaluate(a))


if __name__ == "__main__":
    expressions = Path('0674_i_expressions.txt').read_text().splitlines()
    roots = [parse(line) for line in expressions]
    total = sum(least(a, b) for a, b in combinations(roots, 2))
    print(f"{total % MOD:09d}")
