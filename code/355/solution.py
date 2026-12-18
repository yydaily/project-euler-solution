from math import isqrt


def solve(n):
    factor = [0] * (n + 1)
    base = [0] * (n + 1)
    edges = {}
    root = isqrt(n)
    for p in range(2, n + 1):
        if factor[p]:
            continue
        for j in range(p, n + 1, p):
            factor[j] = p
        power = p
        while power * p <= n:
            power *= p
        base[p] = power
        if p <= root:
            edges[p] = {p: 0}  # Private dummy column for an unused row.

    def support(x):
        while x > 1:
            p = factor[x]
            yield p
            while x % p == 0:
                x //= p

    for x in range(2, n + 1):
        q = factor[x]
        if q > root and 1 < x // q <= root:
            p = factor[x // q]
            if all(t == p for t in support(x // q)):
                gain = x - base[p] - q
                if gain > 0:
                    edges[p][q] = gain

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
    budget = [a + b for a, b in zip(base, price)]
    if total != 1 + sum(budget[1:]) or any(
            sum(budget[p] for p in support(x)) < x for x in range(2, n + 1)):
        raise ValueError("Matching does not certify this bound")
    return total


if __name__ == "__main__":
    print(solve(200000))
