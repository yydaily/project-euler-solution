MOD = 10**9 + 7


def add(bounds, i, j, t):
    if i == -j:
        return t >= 0
    if i == j:
        j, t = 0, t//2
    if abs(i) < abs(j):
        i, j = j, i
    if (-i, -j) in bounds and bounds[-i, -j] < -t:
        return False
    key = i, j
    bounds[key] = min(t, bounds.get(key, t))
    return True


def eliminate(weights, bounds):
    n = len(weights)-1
    if n == 0:
        return 1
    w = weights[n]
    rest, edges = {}, []
    for (i, j), t in bounds.items():
        if abs(i) == n:
            edges.append((i//n, j, t))
        else:
            rest[i, j] = t

    total = 0
    for k, (a, j, t) in enumerate(edges):
        # Substitute x_n = a*(t - x_j). Earlier ties win.
        child = rest.copy()
        for l, (b, h, s) in enumerate(edges):
            if l == k:
                continue
            if not add(child, h, -a*b*j, s-a*b*t-int(a == b and l < k)):
                break
        else:
            reduced = weights[:-1]
            if j:
                factor = w if a*j < 0 else pow(w, -1, MOD)
                reduced[abs(j)] = reduced[abs(j)]*factor % MOD
            scale = pow(w, a*t+int(a > 0), MOD)
            total += a * scale * eliminate(reduced, child)
    return total * pow(w-1, -1, MOD) % MOD


def evaluate(limits):
    bounds = {(-i, 0): 0 for i in range(1, 6)}
    k = 0
    for i in range(1, 6):
        for j in range(i+1, 6):
            bounds[j, i] = limits[k]
            k += 1
    return eliminate([1, 2, 3, 5, 7, 11], bounds)


def solve():
    seq = [1, 7]
    for _ in range(998):
        seq.append((7*seq[-1] + seq[-2]**2) % MOD)
    return sum(evaluate(seq[i:i+10]) for i in range(0, 1000, 10)) % MOD


if __name__ == "__main__":
    print(solve())
