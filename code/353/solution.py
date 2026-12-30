from math import isqrt, pi

import numpy as np


def stations(r):
    # Strip primes 3 mod 4 with odd exponent from each factor of r^2-z^2.
    bad = [1] * (2 * r + 1)
    for p in range(3, 2 * r + 1, 4):
        if bad[p] != 1:
            continue
        for k in range(p, 2 * r + 1, p):
            prev = bad[k // p]
            bad[k] = prev // p if prev % p == 0 else prev * p

    pairs = [[] for _ in bad]
    for a in range(isqrt(2 * r) + 1):
        for b in range(min(a, isqrt(2 * r - a*a)) + 1):
            pairs[a*a + b*b].append((a, b))

    points = []
    for z in range(-r, r + 1):
        u, v = r - z, r + z
        g = bad[u]
        if g != bad[v] and u * v:
            continue
        xy = set()
        if not u * v:
            xy.add((0, 0))
        else:
            for a, b in pairs[u // g]:
                for c, d in pairs[v // g]:
                    for t in (d, -d):
                        x, y = abs(a*c - b*t), abs(a*t + b*c)
                        xy.add((max(x, y) * g, min(x, y) * g))
        points.extend((x, y, z) for x, y in xy)
    return points


def risk(r):
    # Distances are sums of squared arc lengths until the final normalization.
    north = [p for p in stations(r) if p[2] >= 0]
    x, y, z = np.array(north, dtype=np.float64).T.copy()
    dist = np.full(len(z), np.inf)
    dist[-1] = 0
    # Seed upper bounds with feasible paths. The window does not limit Dijkstra.
    for i in range(len(z) - 2, -1, -1):
        block = slice(i + 1, i + 129)
        chord2 = ((x[block] - x[i])**2 + (y[block] - y[i])**2
                  + (z[block] - z[i])**2)
        arcs = 2 * r * np.arcsin(np.sqrt(chord2) / (2 * r))
        dist[i] = np.min(dist[block] + arcs**2)
    best = dist.copy()
    for _ in range(len(z) - 1):
        i = dist.argmin()
        cost = dist[i]
        dist[i] = np.inf
        # A chord is shorter than its arc. Prune by vertical separation first.
        candidates = np.flatnonzero((z - z[i])**2 + cost < best)
        chord2 = ((x[candidates] - x[i])**2 + (y[candidates] - y[i])**2
                  + (z[candidates] - z[i])**2)
        mask = chord2 + cost < best[candidates]
        j = candidates[mask]
        angle = 2 * np.arcsin(np.sqrt(chord2[mask]) / (2 * r))
        best[j] = dist[j] = np.minimum(best[j], cost + (r * angle)**2)

    # One edge joins a northern path to the reflection of another such path.
    answer = np.min(2 * best + (2 * r * np.arcsin(z / r))**2)
    lower = best + z*z
    for i in np.flatnonzero(lower + lower.min() < answer):
        j = np.flatnonzero(lower[:i] + lower[i] < answer)
        if not len(j):
            continue
        chord2 = (x[j] - x[i])**2 + (y[j] - y[i])**2 + (z[j] + z[i])**2
        arcs = 2 * r * np.arcsin(np.sqrt(chord2) / (2 * r))
        answer = min(answer, np.min(best[i] + best[j] + arcs**2))
    return answer / (pi * r)**2


if __name__ == "__main__":
    print(f"{sum(risk(2**n - 1) for n in range(1, 16)):.10f}")
