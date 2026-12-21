MOD = 1000000007


def max_and(n):
    total = 0
    bit = 1
    while bit <= n:
        count = sum(bool(i & bit) for i in range(1, n+1))
        total += bit * (count//2) * ((count+1)//2)
        bit *= 2
    return total


def max_xor(n):
    edges = [(i*i ^ j*j, i, j) for i in range(1, n+1) for j in range(1, i)]
    edges.sort()
    best = [0] * (n+1)
    for w, i, j in edges:
        # Edges of equal weight have disjoint endpoints.
        best[i], best[j] = max(best[i], best[j]+w), max(best[j], best[i]+w)
    return max(best)


def unreachable(n):
    total = 0
    bit = 1
    while bit < n:
        count = [0] * (n//(2*bit)+1)
        for i in range(n):
            if i & bit:
                count[i//(2*bit)] += 1
        for x, a in enumerate(count):
            for y, b in enumerate(count):
                if (x ^ y) < len(count):
                    total += a * b * count[x ^ y]
        bit *= 2
    return total


def solve(n):
    a, b, c = max_and(n), max_xor(n), unreachable(n)
    for _ in range(3, n+1):
        a, b, c = b, c, a*b*c % MOD
    return c


if __name__ == "__main__":
    print(solve(1000))
