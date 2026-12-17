from math import inf
from pathlib import Path


def maximum_saving(graph):
    n = len(graph)
    saving = sum(sum(row[:i]) for i, row in enumerate(graph))
    # Prim's algorithm: cost[v] is the cheapest edge from the tree to v.
    cost = [inf] * n
    cost[0] = 0
    remaining = set(range(n))
    while remaining:
        u = min(remaining, key=cost.__getitem__)
        if cost[u] == inf:
            raise ValueError("Disconnected network")
        remaining.remove(u)
        saving -= cost[u]
        for v in remaining:
            if graph[u][v]:
                cost[v] = min(cost[v], graph[u][v])
    return saving


if __name__ == "__main__":
    with Path(__file__).with_name("in").open() as data:
        rows = (line.replace(",", " ").replace("-", "0").split() for line in data)
        # Skip the optional size header in the repository's copy.
        print(maximum_saving([list(map(int, row)) for row in rows if len(row) > 1]))
