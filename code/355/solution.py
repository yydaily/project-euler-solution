from math import isqrt


def solve(n):
    composite = bytearray(n + 1)
    large = []
    base = [0] * (n + 1)
    edges = {}
    root = isqrt(n)
    for p in range(2, n + 1):
        if composite[p]:
            continue
        if p <= root:
            composite[p*p::p] = bytes([1]) * ((n - p*p) // p + 1)
        power = p
        while power * p <= n:
            power *= p
        base[p] = power
        if p <= root:
            edges[p] = {p: 0}  # Private dummy column for an unused row.
        else:
            large.append(p)

    for p, adj in edges.items():
        for q in large:
            x = p * q
            if x > n:
                break
            while x * p <= n:
                x *= p
            gain = x - base[p] - q
            if gain > 0:
                adj[q] = gain

    # Sparse Hungarian algorithm. Prices give a certificate for all supports.
    price = [0] * (n + 1)
    owner = [0] * (n + 1)
    row = {p: max(adj.values()) for p, adj in edges.items()}
    for p in edges:
        owner[0] = p
        j = 0
        seen, slack, parent = {}, {}, {}
        while owner[j]:
            i = owner[j]
            seen[j] = i
            for k, gain in edges[i].items():
                gap = row[i] + price[k] - gain
                if k not in seen and gap < slack.get(k, n + 1):
                    slack[k], parent[k] = gap, j
            delta = min(slack.values())
            for k, i in seen.items():
                row[i] -= delta
                price[k] += delta
            for k in slack:
                slack[k] -= delta
            j = next(k for k in slack if slack[k] == 0)
            del slack[j]
        while j:
            owner[j] = owner[parent[j]]
            j = parent[j]

    total = 1 + sum(base) + sum(edges[p][q] for q, p in enumerate(owner) if q and p)
    for p in row:
        price[p] = row[p]
    # Each distinct prime contributes once to every multiple, including its powers.
    budget = [0] * (n + 1)
    upper = 1
    for p in list(edges) + large:
        value = base[p] + price[p]
        upper += value
        for x in range(p, n + 1, p):
            budget[x] += value
    if total != upper or any(budget[x] < x for x in range(2, n + 1)):
        raise ValueError("Matching does not certify this bound")
    return total


if __name__ == "__main__":
    print(solve(200000))
